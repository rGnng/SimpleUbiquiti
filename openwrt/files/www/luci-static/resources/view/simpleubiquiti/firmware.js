'use strict';
'require view';
'require rpc';
'require ui';

var callOverview = rpc.declare({ object: 'simpleubiquiti', method: 'overview' });
var callManualCheck = rpc.declare({ object: 'simpleubiquiti', method: 'firmware_manual_check', params: ['model'] });
var callManualDownload = rpc.declare({ object: 'simpleubiquiti', method: 'firmware_manual_download', params: ['download_url', 'sha256'] });

return view.extend({
	load: function() {
		return callOverview();
	},

	renderLocal: function(data, table) {
		var list = (data && data.local_firmware) || [];
		while (table.rows.length > 1) {
			table.deleteRow(1);
		}
		if (!list.length) {
			table.appendChild(E('tr', { 'class': 'tr placeholder' }, [
				E('td', { 'class': 'td', 'colspan': 3 }, E('em', {}, _('No firmware cached in /tmp/simpleubiquiti/firmware/')))
			]));
			return;
		}
		list.forEach(function(f, idx) {
			table.appendChild(E('tr', { 'class': 'tr cbi-rowstyle-' + ((idx % 2) + 1) }, [
				E('td', { 'class': 'td', 'data-title': _('Filename') }, [ f.filename ]),
				E('td', { 'class': 'td', 'data-title': _('Size') }, [ '%1024.1mB'.format(f.size || 0) ]),
				E('td', { 'class': 'td', 'data-title': _('Status') }, [ _('Cached') ])
			]));
		});
	},

	render: function(data) {
		var self = this;
		var localTable = E('table', { 'class': 'table cbi-section-table' }, [
			E('tr', { 'class': 'tr table-titles' }, [
				E('th', { 'class': 'th' }, _('Filename')),
				E('th', { 'class': 'th' }, _('Size')),
				E('th', { 'class': 'th' }, _('Status'))
			])
		]);
		var remoteTable = E('table', { 'class': 'table cbi-section-table' }, [
			E('tr', { 'class': 'tr table-titles' }, [
				E('th', { 'class': 'th' }, _('Platform')),
				E('th', { 'class': 'th' }, _('Version')),
				E('th', { 'class': 'th' }, _('Size')),
				E('th', { 'class': 'th' }, _('SHA256')),
				E('th', { 'class': 'th cbi-section-actions' }, _('Actions'))
			])
		]);
		var modelEl = E('input', { 'class': 'cbi-input-text', 'type': 'text', 'value': 'U6M', 'placeholder': 'U6M / U6-Mesh' });

		self.renderLocal(data, localTable);

		var checkBtn = E('button', {
			'class': 'btn cbi-button cbi-button-action',
			'click': function() {
				while (remoteTable.rows.length > 1) remoteTable.deleteRow(1);
				remoteTable.appendChild(E('tr', { 'class': 'tr placeholder' }, [
					E('td', { 'class': 'td', 'colspan': 5 }, E('em', {}, _('Checking...')))
				]));
				callManualCheck(modelEl.value).then(function(r) {
					while (remoteTable.rows.length > 1) remoteTable.deleteRow(1);
					if (!r || !r.ok) {
						remoteTable.appendChild(E('tr', { 'class': 'tr placeholder' }, [
							E('td', { 'class': 'td', 'colspan': 5 }, E('em', {}, _('Error: ') + ((r && r.error) || 'query failed')))
						]));
						return;
					}
					var results = r.results || [];
					if (!results.length) {
						remoteTable.appendChild(E('tr', { 'class': 'tr placeholder' }, [
							E('td', { 'class': 'td', 'colspan': 5 }, E('em', {}, _('No matching firmware found')))
						]));
						return;
					}
					results.forEach(function(fw, idx) {
						var dlBtn = E('button', {
							'class': 'btn cbi-button cbi-button-apply',
							'click': function() {
								dlBtn.disabled = true;
								dlBtn.textContent = _('Downloading...');
								callManualDownload(fw.download_url, fw.sha256 || '').then(function(dr) {
									dlBtn.disabled = false;
									dlBtn.textContent = _('Download');
									if (dr && dr.ok) {
										ui.addNotification(null, E('p', _('Cached: %s').format(dr.file.filename)));
										callOverview().then(function(d) { self.renderLocal(d, localTable); });
									} else {
										ui.addNotification(null, E('p', _('Error: ') + (dr && dr.error)), 'error');
									}
								});
							}
						}, _('Download'));

						remoteTable.appendChild(E('tr', { 'class': 'tr cbi-rowstyle-' + ((idx % 2) + 1) }, [
							E('td', { 'class': 'td', 'data-title': _('Platform') }, [ fw.platform || fw.product || '-' ]),
							E('td', { 'class': 'td', 'data-title': _('Version') }, [ fw.version || '-' ]),
							E('td', { 'class': 'td', 'data-title': _('Size') }, [ '%1024.1mB'.format(fw.file_size || 0) ]),
							E('td', { 'class': 'td', 'data-title': _('SHA256') }, [ (fw.sha256 || '').slice(0, 16) ]),
							E('td', { 'class': 'td cbi-section-actions nowrap', 'data-title': _('Actions') }, [ dlBtn ])
						]));
					});
				});
			}
		}, _('Check for Updates'));

		return E('div', { 'class': 'cbi-map' }, [
			E('h2', {}, _('Firmware')),
			E('div', { 'class': 'cbi-section' }, [
				E('h3', {}, _('Local Firmware Cache')),
				localTable
			]),
			E('div', { 'class': 'cbi-section' }, [
				E('h3', {}, _('Official Firmware')),
				E('div', { 'class': 'cbi-value' }, [
					E('label', { 'class': 'cbi-value-title' }, _('Model / Platform')),
					E('div', { 'class': 'cbi-value-field' }, [ modelEl, ' ', checkBtn ])
				]),
				remoteTable
			])
		]);
	},

	handleSaveApply: null,
	handleSave: null,
	handleReset: null
});
