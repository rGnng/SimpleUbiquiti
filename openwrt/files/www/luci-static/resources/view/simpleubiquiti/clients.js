'use strict';
'require view';
'require rpc';
'require ui';
'require poll';

var callOverview = rpc.declare({ object: 'simpleubiquiti', method: 'overview' });
var callAlias = rpc.declare({ object: 'simpleubiquiti', method: 'set_client_alias', params: ['mac', 'alias', 'note'] });
var callCmd = rpc.declare({ object: 'simpleubiquiti', method: 'device_command', params: ['mac', 'action', 'sta_mac', 'firmware_file'] });

return view.extend({
	load: function() {
		return callOverview();
	},

	renderRows: function(data, table, searchEl, bandEl) {
		var clients = (data && data.clients) || [];
		var q = (searchEl.value || '').trim().toLowerCase();
		var band = bandEl.value || '';

		var filtered = clients.filter(function(c) {
			if (band && c.band !== band) return false;
			if (!q) return true;
			var hay = ((c.alias || '') + ' ' + (c.hostname || '') + ' ' + (c.ip || '') + ' ' + (c.mac || '') + ' ' + (c.essid || '')).toLowerCase();
			return hay.indexOf(q) !== -1;
		});

		while (table.rows.length > 1) {
			table.deleteRow(1);
		}

		if (!filtered.length) {
			table.appendChild(E('tr', { 'class': 'tr placeholder' }, [
				E('td', { 'class': 'td', 'colspan': 9 }, E('em', {}, _('No active wireless clients')))
			]));
			return;
		}

		filtered.forEach(function(c, idx) {
			var label = c.alias || c.hostname || _('(unnamed)');
			var subName = (c.alias && c.hostname) ? c.hostname : '';
			var sigPct = Math.max(5, Math.min(100, Math.round(((c.signal || -95) + 95) * 1.6)));

			table.appendChild(E('tr', { 'class': 'tr cbi-rowstyle-' + ((idx % 2) + 1) }, [
				E('td', { 'class': 'td', 'data-title': _('Client') }, [
					E('strong', {}, label),
					subName ? E('br') : '',
					subName ? E('small', {}, subName) : ''
				]),
				E('td', { 'class': 'td', 'data-title': _('IP / MAC') }, [
					c.ip || '-',
					E('br'),
					E('small', {}, c.mac)
				]),
				E('td', { 'class': 'td', 'data-title': _('Network') }, [
					c.essid || '-',
					E('br'),
					E('small', {}, (c.band || '-') + ' (ch' + (c.channel || '-') + ')')
				]),
				E('td', { 'class': 'td', 'data-title': _('Mode') }, [ c.proto || '-' ]),
				E('td', { 'class': 'td', 'data-title': _('Signal') }, [
					E('div', { 'class': 'cbi-progressbar', 'title': (c.signal || '-') + ' dBm' }, [
						E('div', { 'style': 'width:' + sigPct + '%' })
					])
				]),
				E('td', { 'class': 'td nowrap', 'data-title': _('Rate (Tx / Rx)') }, [
					(c.tx_rate_mbps || 0) + ' / ' + (c.rx_rate_mbps || 0) + ' Mbps'
				]),
				E('td', { 'class': 'td nowrap', 'data-title': _('Traffic (Rx / Tx)') }, [
					'%1024.1mB / %1024.1mB'.format(c.rx_bytes || 0, c.tx_bytes || 0)
				]),
				E('td', { 'class': 'td nowrap', 'data-title': _('Uptime') }, [
					c.uptime ? '%t'.format(c.uptime) : '-'
				]),
				E('td', { 'class': 'td cbi-section-actions nowrap', 'data-title': _('Actions') }, [
					E('div', {}, [
						E('button', {
							'class': 'btn cbi-button cbi-button-neutral',
							'click': function() {
								var v = prompt(_('Alias for %s:').format(c.mac), c.alias || c.hostname || '');
								if (v === null) return;
								callAlias(c.mac, v, '').then(function() {
									ui.addNotification(null, E('p', _('Alias saved.')));
								});
							}
						}, _('Rename')),
						' ',
						E('button', {
							'class': 'btn cbi-button cbi-button-remove',
							'click': function() {
								if (!confirm(_('Disconnect client %s?').format(c.mac))) return;
								callCmd(c.ap_mac, 'kick-sta', c.mac, '').then(function() {
									ui.addNotification(null, E('p', _('Disconnect command queued.')));
								});
							}
						}, _('Kick'))
					])
				])
			]));
		});
	},

	render: function(data) {
		var self = this;
		var latest = data;
		var searchEl = E('input', { 'class': 'cbi-input-text', 'type': 'text', 'placeholder': _('Filter by name, IP, MAC, or SSID...') });
		var bandEl = E('select', { 'class': 'cbi-input-select' }, [
			E('option', { 'value': '' }, _('All Bands')),
			E('option', { 'value': '5 GHz' }, '5 GHz'),
			E('option', { 'value': '2.4 GHz' }, '2.4 GHz')
		]);

		var table = E('table', { 'class': 'table cbi-section-table' }, [
			E('tr', { 'class': 'tr table-titles' }, [
				E('th', { 'class': 'th' }, _('Client')),
				E('th', { 'class': 'th' }, _('IP / MAC')),
				E('th', { 'class': 'th' }, _('Network')),
				E('th', { 'class': 'th' }, _('Mode')),
				E('th', { 'class': 'th' }, _('Signal')),
				E('th', { 'class': 'th' }, _('Rate (Tx / Rx)')),
				E('th', { 'class': 'th' }, _('Traffic (Rx / Tx)')),
				E('th', { 'class': 'th' }, _('Uptime')),
				E('th', { 'class': 'th cbi-section-actions' }, _('Actions'))
			])
		]);

		var rerender = function() { self.renderRows(latest, table, searchEl, bandEl); };
		searchEl.addEventListener('input', rerender);
		bandEl.addEventListener('change', rerender);

		rerender();

		poll.add(function() {
			return callOverview().then(function(d) {
				latest = d;
				rerender();
			});
		}, 10);

		return E('div', { 'class': 'cbi-map' }, [
			E('h2', {}, _('Clients')),
			E('div', { 'class': 'cbi-section' }, [
				E('div', { 'class': 'cbi-value' }, [
					E('label', { 'class': 'cbi-value-title' }, _('Filter')),
					E('div', { 'class': 'cbi-value-field' }, [ searchEl, ' ', bandEl ])
				]),
				table
			])
		]);
	},

	handleSaveApply: null,
	handleSave: null,
	handleReset: null
});
