'use strict';
'require view';
'require form';

return view.extend({
	render: function() {
		const map = new form.Map('giwifi', 'GIWIFI', '通过路由器自动登录 GIWIFI 校园网。');
		const section = map.section(form.NamedSection, 'main', 'giwifi');

		const enabled = section.option(form.Flag, 'enabled', '启用');
		enabled.rmempty = false;

		const portal = section.option(form.Value, 'portal', '认证门户');
		portal.rmempty = false;
		portal.validate = function(sectionId, value) {
			try {
				const url = new URL(value);
				if (['http:', 'https:'].includes(url.protocol) && !url.username && !url.password)
					return true;
			} catch (error) {
				// Report the invalid URL below.
			}
			return '请输入有效的 HTTP 或 HTTPS 门户地址。';
		};

		const userAgent = section.option(form.Value, 'user_agent', 'User-Agent');
		userAgent.rmempty = false;

		section.option(form.Value, 'username', '账号');
		const password = section.option(form.Value, 'password', '密码');
		password.password = true;

		return map.render();
	}
});
