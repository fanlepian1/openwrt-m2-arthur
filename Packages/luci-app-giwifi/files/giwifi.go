// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type portalForm struct {
	fields url.Values
	online bool
}

func readForm(body []byte) portalForm {
	form := portalForm{fields: make(url.Values)}
	var formID string
	tokens := html.NewTokenizer(bytes.NewReader(body))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return form
		case html.EndTagToken:
			if name, _ := tokens.TagName(); string(name) == "form" {
				formID = ""
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokens.Token()
			if token.Data != "form" && token.Data != "input" {
				continue
			}
			attrs := make(map[string]string)
			for _, attr := range token.Attr {
				attrs[attr.Key] = attr.Val
			}
			if token.Data == "form" {
				formID = attrs["id"]
				continue
			}
			if _, disabled := attrs["disabled"]; disabled {
				continue
			}
			switch {
			case formID == "formData" && attrs["name"] == "si":
				form.online = attrs["value"] != ""
			case formID == "loginForm" && strings.EqualFold(attrs["type"], "hidden") && attrs["name"] != "":
				form.fields.Set(attrs["name"], attrs["value"])
			}
		}
	}
}

func encodeLogin(fields url.Values) (url.Values, error) {
	iv := []byte(fields.Get("iv"))
	if len(iv) != aes.BlockSize {
		return nil, errors.New("login form has an invalid IV")
	}
	plain := []byte(fields.Encode())
	plain = append(plain, make([]byte, (aes.BlockSize-len(plain)%aes.BlockSize)%aes.BlockSize)...)
	// The portal's form uses this public client key and AES-CBC zero padding.
	block, err := aes.NewCipher([]byte("1234567887654321"))
	if err != nil {
		return nil, err
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(plain, plain)
	return url.Values{"data": {base64.StdEncoding.EncodeToString(plain)}, "iv": {string(iv)}}, nil
}

func request(client *http.Client, req *http.Request) (*url.URL, []byte, error) {
	response, err := client.Do(req)
	if err != nil {
		return nil, nil, errors.New("GIWIFI portal request failed")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("GIWIFI portal returned HTTP %d", response.StatusCode)
	}
	const maxBody = 512 * 1024
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBody+1))
	if err != nil || len(body) > maxBody {
		return nil, nil, errors.New("cannot read GIWIFI portal response")
	}
	return response.Request.URL, body, nil
}

func authenticate(portal, userAgent, username, password string) (string, error) {
	parsed, err := url.Parse(portal)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil {
		return "", errors.New("invalid GIWIFI portal URL")
	}
	origin := parsed.Scheme + "://" + parsed.Host
	jar, err := cookiejar.New(nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{
		Jar:       jar,
		Timeout:   12 * time.Second,
		Transport: &http.Transport{},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 || via[0].Method != http.MethodGet || req.URL.User != nil ||
				req.URL.Scheme != parsed.Scheme || !strings.EqualFold(req.URL.Host, parsed.Host) {
				return errors.New("unexpected GIWIFI portal redirect")
			}
			return nil
		},
	}
	defer client.CloseIdleConnections()
	getForm := func(address string) (*url.URL, portalForm, error) {
		req, err := http.NewRequest(http.MethodGet, address, nil)
		if err != nil {
			return nil, portalForm{}, errors.New("invalid GIWIFI portal URL")
		}
		req.Header.Set("User-Agent", userAgent)
		pageURL, body, err := request(client, req)
		return pageURL, readForm(body), err
	}
	pageURL, form, err := getForm(portal)
	if err != nil {
		return "", err
	}
	if !form.online && form.fields.Get("iv") == "" {
		pageURL, form, err = getForm(origin + "/gportal/web/login?has_reload=1")
		if err != nil {
			return "", err
		}
	}
	if form.online {
		return "Already online", nil
	}
	if form.fields.Get("sign") == "" {
		return "", errors.New("portal did not provide a signed GIWIFI login form")
	}
	form.fields.Set("user_account", username)
	form.fields.Set("user_password", password)
	data, err := encodeLogin(form.fields)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, origin+"/gportal/Web/loginAction", strings.NewReader(data.Encode()))
	if err != nil {
		return "", errors.New("invalid GIWIFI portal URL")
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("Origin", origin)
	req.Header.Set("Referer", pageURL.String())
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	_, body, err := request(client, req)
	if err != nil {
		return "", err
	}
	var result struct{ Status json.RawMessage }
	if json.Unmarshal(body, &result) != nil || (string(result.Status) != "1" && string(result.Status) != `"1"`) {
		return "", errors.New("GIWIFI rejected login or requires a browser step")
	}
	return "Login succeeded", nil
}

func main() {
	settings := make(map[string]string)
	for _, name := range []string{"portal", "user_agent", "username", "password"} {
		data, err := exec.Command("uci", "-q", "get", "giwifi.main."+name).Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "GIWIFI setting %s is unavailable\n", name)
			os.Exit(1)
		}
		settings[name] = strings.TrimSuffix(string(data), "\n")
	}
	lastStatus := ""
	for {
		status, err := authenticate(settings["portal"], settings["user_agent"], settings["username"], settings["password"])
		delay := time.Minute
		if err != nil {
			status, delay = err.Error(), 5*time.Minute
		}
		if status != lastStatus {
			fmt.Println(status)
			lastStatus = status
		}
		if len(os.Args) == 2 && os.Args[1] == "--once" {
			if err != nil {
				os.Exit(1)
			}
			return
		}
		time.Sleep(delay)
	}
}
