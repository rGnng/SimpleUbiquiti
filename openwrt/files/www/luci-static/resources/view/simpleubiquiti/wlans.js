'use strict';
'require view';
'require form';

return view.extend({
	render: function() {
		var m, s, o;

		m = new form.Map('simpleubiquiti', _('Wireless'),
			_('Configure wireless networks. Click "Save & Apply" to commit and push changes to managed APs.'));

		s = m.section(form.GridSection, 'wlan', _('Wireless Networks'));
		s.addremove = true;
		s.anonymous = false;
		s.nodescriptions = true;

		o = s.option(form.Value, 'ssid', _('SSID'));
		o.rmempty = false;

		o = s.option(form.Value, 'passphrase', _('WPA Passphrase'));
		o.password = true;
		o.rmempty = false;
		o.datatype = 'minlength(8)';

		o = s.option(form.ListValue, 'band', _('Band'));
		o.value('both', _('2.4 GHz + 5 GHz'));
		o.value('2g', _('2.4 GHz Only'));
		o.value('5g', _('5 GHz Only'));
		o.default = 'both';

		o = s.option(form.Flag, 'enabled', _('Enabled'));
		o.default = '1';
		o.editable = true;

		o = s.option(form.Flag, 'hidden', _('Hide SSID'));
		o.default = '0';
		o.modalonly = true;

		o = s.option(form.Flag, 'wpa3', _('WPA3 Transition'));
		o.default = '0';
		o.modalonly = true;

		return m.render();
	}
});
