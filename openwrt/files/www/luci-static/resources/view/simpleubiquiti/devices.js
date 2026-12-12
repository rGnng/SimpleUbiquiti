'use strict';
'require view';
'require form';
'require rpc';
'require ui';
'require uci';
'require poll';

var callOverview = rpc.declare({ object: 'simpleubiquiti', method: 'overview' });
var callAdopt = rpc.declare({ object: 'simpleubiquiti', method: 'adopt_device', params: ['mac'] });
var callCmd = rpc.declare({ object: 'simpleubiquiti', method: 'device_command', params: ['mac', 'action', 'sta_mac', 'firmware_file'] });

function findLive(overview, mac) {
	if (!overview || !Array.isArray(overview.devices) || !mac) return null;
	var target = String(mac).toLowerCase();
	for (var i = 0; i < overview.devices.length; i++) {
		if (String(overview.devices[i].mac || '').toLowerCase() === target) {
			return overview.devices[i];
		}
	}
	return null;
}

return view.extend({
	load: function() {
		return Promise.all([
			callOverview(),
			uci.load('simpleubiquiti')
		]);
	},

	render: function(loaded) {
		var overview = loaded[0] || {};
		var m, s, o;

		m = new form.Map('simpleubiquiti', _('UniFi Devices'));

		// Unified Devices table: Live Status + UCI Configuration in one native GridSection
		s = m.section(form.GridSection, 'device', _('Devices'));
		s.addremove = false;
		s.anonymous = false;
		s.nodescriptions = true;

		// Helper to resolve live status for a UCI section_id
		var getLive = function(section_id) {
			var mac = uci.get('simpleubiquiti', section_id, 'mac');
			return findLive(overview, mac);
		};

		// Column 1: Name / Model / Hardware ID
		o = s.option(form.Value, 'name', _('Device'));
		o.rmempty = false;
		o.textvalue = function(section_id) {
			var name = uci.get('simpleubiquiti', section_id, 'name') || section_id;
			var d = getLive(section_id);
			var model = d ? (d.model_display || d.model || '') : '';
			var hwMeta = [];
			if (d && d.model && d.model !== model) hwMeta.push(d.model);
			if (d && d.sysid_hex) hwMeta.push(d.sysid_hex);
			if (d && d.chipset) hwMeta.push(d.chipset);
			if (hwMeta.length) model = (model ? model + ' ' : '') + '(' + hwMeta.join(' / ') + ')';
			return E('div', { 'data-su-cell': 'name:' + section_id }, [
				E('strong', {}, name),
				model ? E('br') : '',
				model ? E('small', {}, model) : ''
			]);
		};

		// Column 2: IP / MAC
		o = s.option(form.Value, 'mac', _('IP / MAC'));
		o.datatype = 'macaddr';
		o.rmempty = false;
		o.textvalue = function(section_id) {
			var mac = uci.get('simpleubiquiti', section_id, 'mac') || '-';
			var d = getLive(section_id);
			var ip = (d && d.ip) ? d.ip : '-';
			return E('div', { 'data-su-cell': 'ipmac:' + section_id }, [
				ip,
				E('br'),
				E('small', {}, mac)
			]);
		};

		// Column 3: Live Status / Firmware / Uptime (read-only DummyValue)
		var formatStatus = function(d) {
			if (!d) return _('Offline');
			if (d.adoption_state === 'pending') return _('Adopting...');
			if (!d.adopted) return _('Pending Adoption');
			if (!d.online) return _('Offline');
			if (d.config_synced === false) return _('Applying...');
			return _('Online');
		};
		o = s.option(form.DummyValue, '_status', _('Status'));
		o.modalonly = false;
		o.rawhtml = false;
		o.textvalue = function(section_id) {
			var d = getLive(section_id);
			var statusText = formatStatus(d);
			var fw = (d && d.version) ? ('FW ' + d.version) : '';
			var up = (d && d.uptime) ? ('%t'.format(d.uptime)) : '';
			var sub = [fw, up].filter(Boolean).join(', ');
			return E('div', { 'data-su-cell': 'status:' + section_id }, [
				E('strong', {}, statusText),
				sub ? E('br') : '',
				sub ? E('small', {}, sub) : ''
			]);
		};

		// Column 4: Live Channels / Clients or Switch Ports / CPU & Mem (read-only DummyValue)
		var formatMetrics = function(d) {
			if (!d || !d.online) return { primary: '-', load: '' };
			var load = (d.cpu || d.mem) ? ('CPU ' + (d.cpu || '-') + '%, Mem ' + (d.mem || '-') + '%') : '';
			if (d.family === 'usw' && Array.isArray(d.ports) && d.ports.length) {
				var upCount = d.ports.filter(function(p) { return p.up; }).length;
				return { primary: upCount + '/' + d.ports.length + ' ' + _('ports up'), load: load };
			}
			var ch = (d.channels && d.channels.length) ? d.channels.join(', ') : '-';
			return { primary: ch + ' (' + (d.client_count || 0) + ' ' + _('clients') + ')', load: load };
		};
		o = s.option(form.DummyValue, '_metrics', _('Radio / Ports'));
		o.modalonly = false;
		o.textvalue = function(section_id) {
			var d = getLive(section_id);
			var mInfo = formatMetrics(d);
			if (mInfo.primary === '-') {
				return E('div', { 'data-su-cell': 'metrics:' + section_id }, '-');
			}
			return E('div', { 'data-su-cell': 'metrics:' + section_id }, [
				mInfo.primary,
				mInfo.load ? E('br') : '',
				mInfo.load ? E('small', {}, mInfo.load) : ''
			]);
		};

		// Column 5: LED quick toggle (editable in table + modal)
		o = s.option(form.Flag, 'led_enabled', _('LED'));
		o.default = '0';
		o.editable = true;

		// Modal-only configuration fields
		o = s.option(form.Value, 'auth_key', _('Auth Key'));
		o.password = true;
		o.modalonly = true;
		o.placeholder = '32-char hex x_authkey';

		o = s.option(form.ListValue, 'channel_2g', _('2.4G Channel'));
		o.modalonly = true;
		o.value('0', _('Auto'));
		for (var c2 = 1; c2 <= 13; c2++) {
			o.value(String(c2), String(c2));
		}
		o.default = '0';

		o = s.option(form.ListValue, 'channel_5g', _('5G Channel'));
		o.modalonly = true;
		o.value('0', _('Auto'));
		[36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144, 149, 153, 157, 161, 165].forEach(function(c5) {
			var label = (c5 >= 52 && c5 <= 144) ? (c5 + ' (DFS)') : String(c5);
			o.value(String(c5), label);
		});
		o.default = '0';

		o = s.option(form.Value, 'led_color', _('LED Color (RGB)'));
		o.modalonly = true;
		o.default = '#0069d6';
		o.placeholder = '#0069d6';

		o = s.option(form.Value, 'led_brightness', _('LED Brightness (%)'));
		o.modalonly = true;
		o.datatype = 'range(0,100)';
		o.default = '80';

		// Extend native row actions: Locate, Reboot (+ native Edit)
		var origRowActions = s.renderRowActions.bind(s);
		s.renderRowActions = function(section_id) {
			var td = origRowActions(section_id);
			var mac = uci.get('simpleubiquiti', section_id, 'mac');
			var d = getLive(section_id);
			var fws = (overview && overview.local_firmware) || [];
			if (!mac) return td;

			var extra = [
				E('button', {
					'class': 'btn cbi-button cbi-button-neutral',
					'data-su-locate': section_id,
					'click': function(ev) {
						ev.preventDefault();
						var btn = ev.currentTarget;
						var cur = getLive(section_id);
						var act = (cur && cur.locating) ? 'unlocate' : 'locate';
						callCmd(mac, act, '', '').then(function(r) {
							if (r && r.ok) {
								if (cur) cur.locating = (act === 'locate');
								btn.textContent = (act === 'locate') ? _('Stop Locate') : _('Locate');
								ui.addNotification(null, E('p', act === 'locate' ? _('Locate LED queued.') : _('Stop Locate queued.')));
							} else {
								ui.addNotification(null, E('p', _('Error: ') + ((r && r.error) || _('request failed'))), 'error');
							}
						});
					}
				}, (d && d.locating) ? _('Stop Locate') : _('Locate')),
				' ',
				E('button', {
					'class': 'btn cbi-button cbi-button-reset',
					'click': function(ev) {
						ev.preventDefault();
						if (!confirm(_('Reboot device %s?').format(mac))) return;
						callCmd(mac, 'reboot', '', '').then(function(r) {
							if (r && r.ok) {
								ui.addNotification(null, E('p', _('Reboot command queued.')));
							} else {
								ui.addNotification(null, E('p', _('Error: ') + ((r && r.error) || _('request failed'))), 'error');
							}
						});
					}
				}, _('Reboot')),
				' '
			];

			if (fws.length) {
				extra.push(E('button', {
					'class': 'btn cbi-button cbi-button-action',
					'click': function(ev) {
						ev.preventDefault();
						var fwSelect = E('select', { 'class': 'cbi-input-select' },
							fws.map(function(f) { return E('option', { 'value': f.filename }, f.filename); })
						);
						ui.showModal(_('Firmware Upgrade') + ' (' + mac + ')', [
							E('div', { 'class': 'cbi-value' }, [
								E('label', { 'class': 'cbi-value-title' }, _('Cached Firmware')),
								E('div', { 'class': 'cbi-value-field' }, fwSelect)
							]),
							E('div', { 'class': 'right' }, [
								E('button', { 'class': 'btn cbi-button', 'click': ui.hideModal }, _('Cancel')),
								' ',
								E('button', {
									'class': 'btn cbi-button cbi-button-apply',
									'click': function() {
										var fw = fwSelect.value;
										if (!fw || !confirm(_('Upgrade %s with %s?').format(mac, fw))) return;
										callCmd(mac, 'upgrade', '', fw).then(function(r) {
											ui.hideModal();
											ui.addNotification(null, E('p', r && r.ok ? _('Upgrade command queued.') : _('Error: ') + (r && r.error)));
										});
									}
								}, _('Flash'))
							])
						]);
					}
				}, _('Upgrade')), ' ');
			}

			var container = td.firstElementChild || td;
			extra.reverse().forEach(function(el) {
				if (typeof el === 'string') {
					container.insertBefore(document.createTextNode(el), container.firstChild);
				} else {
					container.insertBefore(el, container.firstChild);
				}
			});
			return td;
		};

		// Unmanaged / newly discovered devices section (only shown when present)
		var uciMacs = {};
		uci.sections('simpleubiquiti', 'device', function(sec) {
			if (sec.mac) uciMacs[String(sec.mac).toLowerCase()] = true;
		});
		var pending = (overview.devices || []).filter(function(d) {
			return !uciMacs[String(d.mac || '').toLowerCase()];
		});
		if (pending.length) {
			var ps = m.section(form.NamedSection, 'config', 'main');
			ps.render = function() {
				var pt = E('table', { 'class': 'table cbi-section-table' }, [
					E('tr', { 'class': 'tr table-titles' }, [
						E('th', { 'class': 'th' }, _('Discovered Device')),
						E('th', { 'class': 'th' }, _('IP / MAC')),
						E('th', { 'class': 'th' }, _('Firmware')),
						E('th', { 'class': 'th cbi-section-actions' }, _('Actions'))
					])
				]);
				pending.forEach(function(d, idx) {
					var act = d.discovered_only
						? E('em', {}, _('Point DNS "unifi" to router or run set-inform'))
						: E('button', {
							'class': 'btn cbi-button cbi-button-action',
							'click': function() {
								callAdopt(d.mac).then(function(r) {
									if (r && r.ok) {
										ui.addNotification(null, E('p', _('Adopt started. Refreshing device list...')));
										window.setTimeout(function() { window.location.reload(); }, 800);
									} else {
										ui.addNotification(null, E('p', _('Error: ') + ((r && r.error) || _('adopt failed'))), 'error');
									}
								});
							}
						}, _('Adopt'));
					pt.appendChild(E('tr', { 'class': 'tr cbi-rowstyle-' + ((idx % 2) + 1) }, [
						E('td', { 'class': 'td' }, [ E('strong', {}, d.name || d.mac), E('br'), E('small', {}, d.model_display || d.model || '-') ]),
						E('td', { 'class': 'td' }, [ d.ip || '-', E('br'), E('small', {}, d.mac) ]),
						E('td', { 'class': 'td' }, [ d.version || '-' ]),
						E('td', { 'class': 'td cbi-section-actions nowrap' }, [ act ])
					]));
				});
				return E('div', { 'class': 'cbi-section' }, [
					E('h3', {}, _('Pending Adoption')),
					pt
				]);
			};
		}

		// Controller global settings (collapsed by default)
		s = m.section(form.NamedSection, 'config', 'main');
		s.addremove = false;
		var origCtrlRender = s.render.bind(s);
		s.render = function() {
			return Promise.resolve(origCtrlRender()).then(function(node) {
				return E('details', { 'class': 'cbi-section' }, [
					E('summary', { 'style': 'cursor:pointer;font-size:1.15em;font-weight:bold;padding:6px 0;' }, _('Controller Settings')),
					node
				]);
			});
		};

		o = s.option(form.Flag, 'enabled', _('Enable Controller'));
		o.default = '1';

		o = s.option(form.Value, 'inform_port', _('Inform Port'));
		o.datatype = 'port';
		o.default = '8080';

		o = s.option(form.ListValue, 'country_code', _('Country / Region'));
		o.value('156', 'China (CN)');
		o.value('344', 'Hong Kong (HK)');
		o.value('158', 'Taiwan (TW)');
		o.value('840', 'United States (US)');
		o.value('392', 'Japan (JP)');
		o.value('410', 'South Korea (KR)');
		o.value('702', 'Singapore (SG)');
		o.value('826', 'United Kingdom (GB)');
		o.value('276', 'Germany (DE)');
		o.value('250', 'France (FR)');
		o.value('36', 'Australia (AU)');
		o.value('124', 'Canada (CA)');
		o.default = '156';

		o = s.option(form.ListValue, 'timezone', _('Timezone'));
		o.value('CST-8', 'UTC+8 (CST-8 / Asia/Shanghai)');
		o.value('JST-9', 'UTC+9 (JST-9 / Asia/Tokyo)');
		o.value('UTC0', 'UTC+0 (UTC)');
		o.value('CET-1CEST,M3.5.0,M10.5.0/3', 'UTC+1 (Europe/Berlin)');
		o.value('EST5EDT,M3.2.0,M11.1.0', 'UTC-5 (America/New_York)');
		o.value('PST8PDT,M3.2.0,M11.1.0', 'UTC-8 (America/Los_Angeles)');
		o.default = 'CST-8';

		o = s.option(form.Value, 'ssh_username', _('Device SSH Username'));
		o.default = 'ubnt';

		o = s.option(form.Value, 'bind_interface', _('Management Interface'));
		o.placeholder = 'br-lan';
		o.rmempty = true;

		o = s.option(form.Value, 'advertise_ip', _('Advertised Inform IP'));
		o.datatype = 'ip4addr';
		o.placeholder = 'auto';
		o.rmempty = true;

		// Background live status refresh without disturbing form edits
		poll.add(function() {
			return callOverview().then(function(fresh) {
				overview = fresh || {};
				uci.sections('simpleubiquiti', 'device', function(sec) {
					var sid = sec['.name'];
					var d = findLive(overview, sec.mac);
					var stCell = document.querySelector('[data-su-cell="status:' + sid + '"]');
					if (stCell) {
						var statusText = formatStatus(d);
						var fw = (d && d.version) ? ('FW ' + d.version) : '';
						var up = (d && d.uptime) ? ('%t'.format(d.uptime)) : '';
						var sub = [fw, up].filter(Boolean).join(', ');
						stCell.innerHTML = '';
						stCell.appendChild(E('strong', {}, statusText));
						if (sub) {
							stCell.appendChild(E('br'));
							stCell.appendChild(E('small', {}, sub));
						}
					}
					var locBtn = document.querySelector('[data-su-locate="' + sid + '"]');
					if (locBtn) {
						locBtn.textContent = (d && d.locating) ? _('Stop Locate') : _('Locate');
					}
					var mtCell = document.querySelector('[data-su-cell="metrics:' + sid + '"]');
					if (mtCell) {
						mtCell.innerHTML = '';
						var mInfo = formatMetrics(d);
						if (mInfo.primary === '-') {
							mtCell.textContent = '-';
						} else {
							mtCell.appendChild(document.createTextNode(mInfo.primary));
							if (mInfo.load) {
								mtCell.appendChild(E('br'));
								mtCell.appendChild(E('small', {}, mInfo.load));
							}
						}
					}
				});
			});
		}, 10);

		return m.render();
	}
});
