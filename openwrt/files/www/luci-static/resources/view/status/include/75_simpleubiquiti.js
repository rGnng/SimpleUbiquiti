'use strict';
'require baseclass';
'require rpc';

var callOverview = rpc.declare({
	object: 'simpleubiquiti',
	method: 'overview'
});

return baseclass.extend({
	title: _('UniFi Devices'),

	load: function() {
		return L.resolveDefault(callOverview(), {});
	},

	render: function(data) {
		var devices = (data && Array.isArray(data.devices)) ? data.devices : [];
		var table = E('table', { 'class': 'table' }, [
			E('tr', { 'class': 'tr table-titles' }, [
				E('th', { 'class': 'th' }, _('Name')),
				E('th', { 'class': 'th' }, _('Model')),
				E('th', { 'class': 'th' }, _('IP Address')),
				E('th', { 'class': 'th' }, _('Status')),
				E('th', { 'class': 'th' }, _('Channels')),
				E('th', { 'class': 'th' }, _('Clients')),
				E('th', { 'class': 'th' }, _('CPU / Memory')),
				E('th', { 'class': 'th' }, _('Uptime'))
			])
		]);

		if (!devices.length) {
			table.appendChild(E('tr', { 'class': 'tr placeholder' }, [
				E('td', { 'class': 'td', 'colspan': 8 }, E('em', {}, _('No UniFi devices found')))
			]));
			return table;
		}

		devices.forEach(function(d, idx) {
			var statusText = !d.adopted ? _('Pending Adoption') : (d.online ? _('Online') : _('Offline'));
			var loadText = (d.cpu || d.mem) ? ((d.cpu || '-') + '% / ' + (d.mem || '-') + '%') : '-';
			var uptimeText = d.uptime ? '%t'.format(d.uptime) : '-';

			table.appendChild(E('tr', { 'class': 'tr cbi-rowstyle-' + ((idx % 2) + 1) }, [
				E('td', { 'class': 'td', 'data-title': _('Name') }, [ E('strong', {}, d.name || d.mac) ]),
				E('td', { 'class': 'td', 'data-title': _('Model') }, [ d.model_display || d.model || '-' ]),
				E('td', { 'class': 'td', 'data-title': _('IP Address') }, [ d.ip || '-' ]),
				E('td', { 'class': 'td', 'data-title': _('Status') }, [ statusText ]),
				E('td', { 'class': 'td', 'data-title': _('Channels') }, [ (d.channels && d.channels.length) ? d.channels.join(', ') : '-' ]),
				E('td', { 'class': 'td', 'data-title': _('Clients') }, [ String(d.client_count || 0) ]),
				E('td', { 'class': 'td', 'data-title': _('CPU / Memory') }, [ loadText ]),
				E('td', { 'class': 'td', 'data-title': _('Uptime') }, [ uptimeText ])
			]));
		});

		return table;
	}
});
