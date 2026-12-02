#!/usr/bin/python3
# SPDX-License-Identifier: MIT

import base64
import json
import subprocess
import sys
import time
from html.parser import HTMLParser
from http.cookiejar import CookieJar
from urllib.parse import urlencode, urljoin, urlsplit
from urllib.request import (
    HTTPRedirectHandler,
    HTTPCookieProcessor,
    ProxyHandler,
    Request,
    build_opener,
)


class PortalError(Exception):
    pass


class PortalForm(HTMLParser):
    def __init__(self, html):
        super().__init__()
        self.form_id = None
        self.login_fields = {}
        self.online = False
        self.feed(html)

    def handle_starttag(self, tag, attributes):
        attrs = dict(attributes)
        if tag == "form":
            self.form_id = attrs.get("id")
        if tag != "input" or "disabled" in attrs:
            return
        if self.form_id == "formData" and attrs.get("name") == "si":
            self.online = bool(attrs.get("value"))
        if self.form_id == "loginForm" and attrs.get("type", "text").lower() == "hidden":
            if name := attrs.get("name"):
                self.login_fields[name] = attrs.get("value") or ""

    def handle_endtag(self, tag):
        if tag == "form":
            self.form_id = None


def origin_of(url):
    parts = urlsplit(url)
    if parts.scheme not in ("http", "https") or not parts.hostname or parts.username is not None:
        raise PortalError("Invalid portal URL")
    return f"{parts.scheme}://{parts.netloc}"


class PortalRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        if req.get_method() != "GET" or origin_of(req.full_url) != origin_of(newurl):
            raise PortalError("Unexpected portal redirect")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


def portal_request(opener, request):
    with opener.open(request, timeout=12) as response:
        body = response.read(512 * 1024 + 1)
        if len(body) > 512 * 1024:
            raise PortalError("Portal response is too large")
        return response.geturl(), body.decode("utf-8-sig", errors="replace")


def encode_login(fields):
    iv = fields.get("iv", "")
    iv_bytes = iv.encode()
    if len(iv_bytes) != 16:
        raise PortalError("Login form has an invalid IV")
    payload = urlencode(fields).encode()
    payload += b"\x00" * (-len(payload) % 16)
    # The portal's password form uses this public client key and AES-CBC zero padding.
    key = b"1234567887654321"
    encrypted = subprocess.run(
        ["openssl", "enc", "-aes-128-cbc", "-K", key.hex(), "-iv", iv_bytes.hex(), "-nopad"],
        input=payload,
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
        check=True,
        timeout=10,
    ).stdout
    return urlencode({"data": base64.b64encode(encrypted), "iv": iv}).encode()


def authenticate(portal, user_agent, username, password):
    origin = origin_of(portal)
    opener = build_opener(ProxyHandler({}), PortalRedirect(), HTTPCookieProcessor(CookieJar()))
    opener.addheaders = [("User-Agent", user_agent)]

    page_url, html = portal_request(opener, portal)
    form = PortalForm(html)
    if form.online:
        return "Already online"
    if not form.login_fields.get("iv"):
        page_url, html = portal_request(opener, urljoin(origin, "/gportal/web/login?has_reload=1"))
        form = PortalForm(html)
        if form.online:
            return "Already online"
    if not form.login_fields.get("sign"):
        raise PortalError("Portal did not provide a signed login form")

    form.login_fields.update(user_account=username, user_password=password)
    request = Request(
        urljoin(origin, "/gportal/Web/loginAction"),
        data=encode_login(form.login_fields),
        headers={
            "Origin": origin,
            "Referer": page_url,
            "X-Requested-With": "XMLHttpRequest",
        },
    )
    _, body = portal_request(opener, request)
    result = json.loads(body)
    if not isinstance(result, dict) or str(result.get("status")) != "1":
        raise PortalError("GIWIFI rejected login or requires a browser step")
    return "Login succeeded"


def uci_option(name):
    return subprocess.check_output(["uci", "-q", "get", f"giwifi.main.{name}"], text=True).rstrip("\n")


def main():
    once = sys.argv[1:] == ["--once"]
    settings = [uci_option(name) for name in ("portal", "user_agent", "username", "password")]
    last_status = None
    while True:
        try:
            status = authenticate(*settings)
            delay = 60
        except PortalError as error:
            status, delay = str(error), 300
        except (OSError, ValueError, subprocess.SubprocessError) as error:
            status, delay = f"Portal request failed ({type(error).__name__})", 300
        if status != last_status:
            print(status, flush=True)
            last_status = status
        if once:
            return int(delay != 60)
        time.sleep(delay)


if __name__ == "__main__":
    sys.exit(main())
