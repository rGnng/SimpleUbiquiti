# UniFi OS Server 6.0.24 · Device identification

[Protocol and offline design](README.md) · [All devices](devices.csv) · [APs](aps.csv) · [Switches](switches.csv) · [Controller models](controller-models.csv) · [Full identifiers](catalog.json)

The two bundled UIDBs describe **701 records**. The Network application separately names **247 models**. These overlap. A model match identifies a candidate and never authorizes provisioning.

Start with the model code and hexadecimal system ID. Use SKU and alias only to narrow the list. System IDs may repeat. A dash means the source supplied no value. The first eight characters of the UIDB UUID link each row to the full JSON record.

| Section | Records |
| --- | ---: |
| [AP family](#ap-family) | 74 |
| [Switch family](#switch-family) | 95 |
| [Other records](#other-records) | 532 |
| [Additional controller codes](#additional-controller-codes) | 23 |
| [Additional firmware labels](#additional-firmware-labels) | 8 |

## Reading the tables

The first two tables use Core's Network family. The kind column shows the physical category, which can differ. Of 74 uap records, 67 are classified as access points. Of 95 usw records, 87 are switches. Power and LTE products need separate handling. Other physical switches and APs appear under their own headings below.

Model is the UIDB spelling. Codes are compiled Network identifiers linked by system ID, with an exact model required for shared IDs. A code can describe a different hardware revision of the same product. Chipset refers to the primary model. See the controller CSV for each revision. The firmware column gives the catalog minimum, with no guarantee of support. Radio keys ng, na and 6e are catalog labels. Confirm actual radios and capabilities on the device.

Core supplies the primary fields. Both files contribute aliases. USWED99 appears only in Core UIDB and the compiled list. USWED9B has Network metadata only in Core and no matching compiled entry. For ambiguous or contradictory matches, keep the device read-only.

## AP family

| SKU | Kind | Model | System IDs | Codes | Chipset | Ports | Radios | Min FW | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| E7 | access-point | UAPA697 | 0xa697 | UAPA697 | QCA_MIAMI | 1 | 6e na ng | 7.0.41 | 5368bc8c |
| E7-Audience | access-point | UAPA699 | 0xa699 | UAPA699 | QCA_MIAMI | 1 | 6e na | 7.0.45 | cb059c48 |
| E7-Audience-EU | access-point | UAPA6AB | 0xa6ab | UAPA6AB | QCA_MIAMI | 1 | 6e na | 7.0.45 | 0226f4eb |
| E7-Audience-Indoor | access-point | UAPA6AF | 0xa6af | UAPA6AF | QCA_MIAMI | 1 | 6e na | 7.0.45 | 58d2e5e3 |
| E7-Campus | access-point | UAPA698 | 0xa698 | UAPA698 | QCA_MIAMI | 1 | 6e na ng | 7.0.45 | 0bffc510 |
| E7-Campus-EU | access-point | UAPA6B1 | 0xa6b1 | UAPA6B1 | QCA_MIAMI | 1 | na ng | 7.0.45 | 7d71a15d |
| E7-Campus-Indoor | access-point | UAPA6BC | 0xa6bc | UAPA6BC | QCA_MIAMI | 1 | 6e na ng | 7.0.45 | 986873ae |
| PICOM2HP | radio | p2N | 0xe302 | P2N | ATHEROS | 1 | na ng | 4.0.6 | f52c4866 |
| U-LTE | tool | ULTE | 0xe611 | ULTE | ATHEROS | 1 | na ng | 4.0.6 | 0155dcf2 |
| U-LTE-Backup Pro | tool | ULTEPUS | 0xe613 | ULTEPUS | ATHEROS | 1 | na ng | 4.0.6 | 089999e2 |
| U-LTE-Backup Pro | tool | ULTEPEU | 0xe612 | ULTEPEU | ATHEROS | 1 | na ng | 4.0.6 | 5dc0d4df |
| U6+ | access-point | UAPL6 | 0xa642 | UAPL6 | MEDIATEK | 1 | na ng | 6.4.4 | 12923dc3 |
| U6-Enterprise | access-point | U6ENT | 0xa654 | U6ENT | QCA_MAPLE | 1 | 6e na ng | 5.55.12 | 6b036438 |
| U6-Enterprise-IW | access-point | U6ENTIW | 0xa656 | U6ENTIW | QCA_MAPLE | 5 | 6e na ng | 5.76.0 | 34d4210e |
| U6-Extender | access-point | UAE6 | 0xa613 | UAE6 | MEDIATEK | 1 | na ng | 5.29.0 | 320b3bea |
| U6-Extender | access-point | U6EXT | 0xa653 | U6EXT | QCA_MAPLE | 1 | na ng | 5.67.0 | 5aabd026 |
| U6-IW | access-point | UAIW6 | 0xa610 | UAIW6 | MEDIATEK | 5 | na ng | 5.29.0 | 43d58997 |
| U6-IW | access-point | U6IW | 0xa652 | U6IW | QCA_MAPLE | 5 | na ng | 5.66.0 | a02124c0 |
| U6-Lite | access-point | UAL6 | 0xa612 | UAL6 | MEDIATEK | 1 | na ng | 5.29.0 | 3aee50f4 |
| U6-LR | access-point | UALR6v3 | 0xa638 | UALR6V3 | MEDIATEK | 1 | na ng | 5.42.0 | 5e57b05c |
| U6-LR | access-point | UALR6v2 | 0xa620 | UALR6V2 | MEDIATEK | 1 | na ng | 5.42.0 | 85d305d0 |
| U6-LR-EA | access-point | UALR6 | 0xa614 | UALR6 | MEDIATEK | 1 | na ng | 5.29.0 | 38c08a41 |
| U6-Mesh | access-point | UAM6 | 0xa611 | UAM6 | MEDIATEK | 1 | na ng | 5.29.0 | 3deebb13 |
| U6-Mesh | access-point | U6M | 0xa651 | U6M | QCA_MAPLE | 1 | na ng | 5.55.10 | 791d524b |
| U6-Mesh-Pro | access-point | U6MP | 0xa6a1 | U6MP | QCA_MAPLE | 2 | na ng | 4.0.6 | eda1fb32 |
| U6-PLUS-LR | access-point | UALRPL6 | 0xa643 | UALRPL6 | MEDIATEK | 1 | na ng | 6.4.4 | fa66c9b2 |
| U6-Pro | access-point | UAP6MP | 0xa650 | UAP6MP | QCA_MAPLE | 1 | na ng | 5.44.1 | c8d6f561 |
| U7-Industrial | access-point | UAPA6BE | 0xa6be | UAPA6BE | QCA_MIAMI | 1 | na ng | 7.0.0 | 5c631750 |
| U7-IW | access-point | UAPA6A5 | 0xa6a5 | UAPA6A5 | QCA_MIAMI | 3 | na ng | 7.0.0 | 40b122e5 |
| U7-Lite | access-point | UAPA693 | 0xa693 | UAPA693 | QCA_MIAMI | 1 | na ng | 7.0.0 | 1278cff4 |
| U7-LR | access-point | UAPA6B3 | 0xa6b3 | UAPA6B3 | MEDIATEK | 1 | na ng | 7.0.0 | bcf24383 |
| U7-Mesh | access-point | UAPA69E | 0xa69e | UAPA69E | QCA_MIAMI | 1 | na ng | 7.0.64 | cef90428 |
| U7-Outdoor | access-point | UKPW | 0xa688 | UKPW | QCA_MIAMI | 1 | na ng | 7.0.0 | b78acf89 |
| U7-Pro | access-point | U7PRO | 0xa682 | U7PRO | QCA_MIAMI | 1 | 6e na ng | 7.0.0 | fa3e6687 |
| U7-Pro-Max | access-point | U7PROMAX | 0xa696 | U7PROMAX | QCA_MIAMI | 1 | 6e na ng | 7.0.0 | 70d54c57 |
| U7-Pro-Outdoor | access-point | UAPA6A6 | 0xa6a6 | UAPA6A6 | QCA_MIAMI | 1 | 6e na ng | 7.0.64 | 28b9fb3e |
| U7-Pro-Outdoor-EU | access-point | UAPA6B0 | 0xa6b0 | UAPA6B0 | QCA_MIAMI | 1 | na ng | 7.0.64 | 6a08c01f |
| U7-Pro-Wall | access-point | U7PIW | 0xa686 | U7PIW | QCA_MIAMI | 1 | 6e na ng | 7.0.0 | a159c513 |
| U7-Pro-XG | access-point | UAPA6A9 | 0xa6a9 | UAPA6A9 | QCA_MIAMI | 1 | 6e na ng | 7.0.0 | 88237e91 |
| U7-Pro-XG-B | access-point | UAPA6AE | 0xa6ae | UAPA6AE | QCA_MIAMI | 1 | 6e na ng | 7.0.0 | 6f5cefaf |
| U7-Pro-XG-Wall | access-point | UAPA6BA | 0xa6ba | UAPA6BA | QCA_MIAMI | 1 | 6e na ng | 7.0.0 | 5d00a4db |
| U7-Pro-XGS | access-point | UAPA6A4 | 0xa6a4 | UAPA6A4 | QCA_MIAMI | 1 | 6e na ng | 7.0.0 | e5868c5e |
| U7-Pro-XGS-B | access-point | UAPA6AC | 0xa6ac | UAPA6AC | QCA_MIAMI | 1 | 6e na ng | 7.0.0 | e31bdf35 |
| UAP | access-point | U2S48 | 0xe542 0xe502 | U2S48 BZ2 | ATHEROS | 1 | na ng | 4.0.6 | ed103a3b |
| UAP-AC | access-point | U7Ev2 | 0xe920 0xe900 | U7EV2 U7E | BROADCOM | 2 | na ng | 4.0.6 | acabff5f |
| UAP-AC-EDU | access-point | U7EDU | 0xe547 | U7EDU | ATHEROS | 1 | na ng | 4.0.6 | 13ddabd6 |
| UAP-AC-HD | access-point | U7HD | 0xe530 | U7HD | AKRONITE | 1 | na ng | 4.0.6 | bc0e1444 |
| UAP-AC-IW | access-point | U7IW | 0xe587 | U7IW | ATHEROS | 3 | na ng | 4.0.6 | 0ff522c9 |
| UAP-AC-IW-Pro | access-point | U7IWP | 0xe597 | U7IWP | ATHEROS | 3 | na ng | 4.0.6 | 7a1db3e5 |
| UAP-AC-LITE | access-point | U7LT | 0xe517 | U7LT | ATHEROS | 1 | na ng | 4.0.6 | 181ce560 |
| UAP-AC-LR | access-point | U7LR | 0xe527 | U7LR | ATHEROS | 1 | na ng | 4.0.6 | e47c4f7c |
| UAP-AC-M | access-point | U7MSH | 0xe557 | U7MSH | ATHEROS | 1 | na ng | 4.0.6 | d21c5e6d |
| UAP-AC-M-PRO | access-point | U7MP | 0xe567 | U7MP | ATHEROS | 1 | na ng | 4.0.6 | 4fe04b74 |
| UAP-AC-Outdoor | access-point | U7O | 0xe910 | U7O | BROADCOM | 2 | na ng | 4.0.6 | d5ac5867 |
| UAP-AC-Pro | access-point | U7PG2 | 0xe537 | U7PG2 | ATHEROS | 2 | na ng | 4.0.6 | 39b470a0 |
| UAP-AC-SHD | access-point | U7SHD | 0xe540 | U7SHD | AKRONITE | 1 | na ng | 4.0.6 | 1e6b3848 |
| UAP-BeaconHD | access-point | UDMB | 0xec25 | UDMB | MEDIATEK | 1 | na ng | 4.0.6 | 345e7d69 |
| UAP-FlexHD | access-point | UFLHD | 0xec26 | UFLHD | MEDIATEK | 1 | na ng | 4.0.6 | f84319ea |
| UAP-IW | access-point | U2IW | 0xe592 | U2IW | ATHEROS | 3 | na ng | 4.0.6 | bcc0a8ac |
| UAP-IW-HD | access-point | UHDIW | 0xec22 | UHDIW | MEDIATEK | 5 | na ng | 4.0.6 | f4ad7798 |
| UAP-LR | access-point | U2L48 | 0xe552 0xe512 | U2L48 BZ2LR | ATHEROS | 1 | na ng | 4.0.6 | 7ded8c1e |
| UAP-LRv2 | access-point | U2Lv2 | 0xe582 | U2LV2 | ATHEROS | 1 | na ng | 4.0.6 | 53607bcb |
| UAP-nanoHD | access-point | U7NHD | 0xec20 | U7NHD | MEDIATEK | 1 | na ng | 4.0.6 | 847aa05f |
| UAP-Outdoor | access-point | U2O | 0xe532 | U2O | ATHEROS | 1 | na ng | 4.0.6 | 80482989 |
| UAP-Outdoor+ | access-point | U2HSR | 0xe562 | U2HSR | ATHEROS | 1 | na ng | 4.0.6 | b3ff0a59 |
| UAP-Outdoor-5 | access-point | U5O | 0xe515 | U5O | ATHEROS | 1 | na | 4.0.6 | d0c96929 |
| UAP-Pro | access-point | U7P | 0xe507 | U7P | ATHEROS | 2 | na ng | 4.0.6 | 4bb12a25 |
| UAP-XG | access-point | UCXG | 0xe560 | UCXG | AKRONITE | 1 | na ng | 4.0.6 | 70b77741 |
| UAPv2 | access-point | U2Sv2 | 0xe572 | U2SV2 | ATHEROS | 1 | na ng | 4.0.6 | c38fdc61 |
| UK-Ultra | gateway | U7UKU | 0xdca8 | U7UKU | ATHEROS | 1 | na ng | 4.0.6 | b106f982 |
| USP-Plug | power-supply | UP1 | 0xee73 | UP1 | ESPRESSIF | 1 | na ng | 1.1.0 | 4aa601aa |
| USP-Strip | power-supply | UP6 | 0xee74 | UP6 | ESPRESSIF | 1 | na ng | 2.0.0 | fb410453 |
| UWB-XG | access-point | UXSDM | 0xe580 | UXSDM | AKRONITE | 1 | na | 4.0.6 | f1b7c72f |
| UWB-XG-BK | access-point | UXBSDM | 0xe585 | UXBSDM | AKRONITE | 1 | na | 4.0.6 | 345a2ec1 |

## Switch family

| SKU | Kind | Model | System IDs | Codes | Chipset | Ports | Min FW | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EAV-Fiber | switch | USWF002 | 0xf002 | USWF002 | MARVELL | 23 | 4.0.6 | e006afb6 |
| EAV-XG-24-PoE | switch | USWF001 | 0xf001 | USWF001 | MARVELL | 29 | 4.0.6 | 0d21bf71 |
| ECS-24-PoE | switch | USWF067 | 0xf067 | USWF067 | MARVELL | 26 | 4.0.6 | 0b89137d |
| ECS-24S | switch | USWF005 | 0xf005 | USWF005 | MARVELL | 31 | 4.0.6 | eadbaa84 |
| ECS-24S-PoE | switch | USWF004 | 0xf004 | USWF004 | MARVELL | 31 | 4.0.6 | 07b17b1d |
| ECS-48-PoE | switch | USWF069 | 0xf069 | USWF069 | MARVELL | 52 | 4.0.6 | a503171e |
| ECS-48S | switch | USWF007 | 0xf007 | USWF007 | MARVELL | 55 | 4.0.6 | 5c2416a9 |
| ECS-48S-PoE | switch | USWF006 | 0xf006 | USWF006 | MARVELL | 55 | 4.0.6 | 0d17e9ba |
| ECS-Aggregation | switch | USWF066 | 0xf066 | USWF066 | FALCON | 54 | 0.1.7 | ba23322a |
| ECS-Core | switch | USWF07D | 0xf07d | USWF07D | FALCON | 33 | 0.1.7 | 406ace50 |
| UPS-2U-EU | power-supply | USWDA26 | 0xda26 | USWDA26 | ESPRESSIF | 1 | 1.3.4 | b5c0849b |
| UPS-2U-US | power-supply | USWDA25 | 0xda25 | USWDA25 | ESPRESSIF | 1 | 1.3.4 | 8c892836 |
| UPS-Tower-EU | power-supply | USWDA24 | 0xda24 | USWDA24 | ESPRESSIF | 1 | 1.3.4 | a7cb6248 |
| UPS-Tower-US | power-supply | USWDA23 | 0xda23 | USWDA23 | ESPRESSIF | 1 | 1.3.4 | 328099cb |
| US-16-150W | switch | US16P150 | 0xeb21 0xeb22 | US16P150 S216150 | BROADCOM | 18 | 4.0.6 | 34cb6371 |
| US-16-XG | switch | USXG | 0xeb20 | USXG | BROADCOM | 16 | 4.0.6 | c0563b69 |
| US-24-250W | switch | US24P250 | 0xeb31 0xeb34 | US24P250 S224250 | BROADCOM | 26 | 4.0.6 | fc91bf40 |
| US-24-500W | switch | US24P500 | 0xeb32 0xeb35 | US24P500 S224500 | BROADCOM | 26 | 4.0.6 | a789749d |
| US-24-G1 | switch | US24 | 0xeb30 | US24 | BROADCOM | 26 | 4.0.6 | b4a5f4be |
| US-48-500W | switch | US48P500 | 0xeb62 0xeb64 | US48P500 S248500 | BROADCOM | 52 | 4.0.6 | 77d2e3c4 |
| US-48-750W | switch | US48P750 | 0xeb63 0xeb65 | US48P750 S248750 | BROADCOM | 52 | 4.0.6 | b2046642 |
| US-48-G1 | switch | US48 | 0xeb60 | US48 | BROADCOM | 52 | 4.0.6 | 123b7f0d |
| US-8 | switch | US8 | 0xeb19 | US8 | BROADCOM | 8 | 4.0.6 | 4b36fcb3 |
| US-8 | switch | USC8 | 0xed01 | USC8 | MICROSEMI | 8 | 4.0.6 | c0741279 |
| US-8-150W | switch | USC8P150 | 0xed03 0xeb10 0xeb11 | USC8P150 US8P150 S28150 | MICROSEMI | 10 | 4.0.6 | b1b2fbb6 |
| US-8-60W | switch | USC8P60 | 0xed02 0xeb18 | USC8P60 US8P60 | MICROSEMI | 8 | 4.0.6 | 362d2d31 |
| US-L2-24-PoE | switch | US24PL2 | 0xeb33 | US24PL2 | BROADCOM | 26 | 4.0.6 | 9b793384 |
| US-L2-48-PoE | switch | US48PL2 | 0xeb66 | US48PL2 | BROADCOM | 52 | 4.0.6 | 1e69003c |
| US-XG-6PoE | switch | US6XG150 | 0xeb23 | US6XG150 | BROADCOM | 6 | 4.0.6 | 3c396908 |
| USP-PDU-HD | power-supply | USPPDUHD | 0xed15 | USPPDUHD | MEDIATEK | 1 | 4.0.6 | 3d59ef70 |
| USP-PDU-Pro | power-supply | USPPDUP | 0xed12 | USPPDUP | MEDIATEK | 1 | 4.0.6 | 79e1c24d |
| USP-RPS | power-supply | USPRPS | 0xed11 | USPRPS | MEDIATEK | 1 | 4.0.6 | 1d905584 |
| USP-RPS-Pro | power-supply | USPRPSP | 0xed13 | USPRPSP | MEDIATEK | 1 | 4.0.6 | c1e64a8b |
| USW-16-PoE | switch | USL16PB | 0xed2e | USL16PB | REALTEK | 18 | 4.0.6 | 04b22422 |
| USW-16-PoE | switch | USL16P | 0xed20 | USL16P | REALTEK | 18 | 4.0.6 | d953ec3e |
| USW-24 | switch | USL24B | 0xed51 | USL24B | REALTEK | 26 | 4.0.6 | 2444596d |
| USW-24 | switch | USL24 | 0xed24 | USL24 | REALTEK | 26 | 4.0.6 | f8988ed4 |
| USW-24-PoE | switch | USL24P | 0xed21 | USL24P | REALTEK | 26 | 4.0.6 | 6c244018 |
| USW-24-PoE | switch | USL24PB | 0xed50 | USL24PB | REALTEK | 26 | 4.0.6 | 981eeb6e |
| USW-24-PoE | switch | USWED08 | 0xed08 | USWED08 | REALTEK | 26 | 4.0.6 | bb72409f |
| USW-48 | switch | USL48 | 0xed25 | USL48 | REALTEK | 52 | 4.0.6 | 1d98afcd |
| USW-48 | switch | USL48B | 0xed53 | USL48B | REALTEK | 52 | 4.0.6 | 304ff3f6 |
| USW-48-PoE | switch | USL48P | 0xed22 | USL48P | REALTEK | 52 | 4.0.6 | 27447c8b |
| USW-48-PoE | switch | USL48PB | 0xed52 | USL48PB | REALTEK | 52 | 4.0.6 | 51bc007d |
| USW-Aggregation | switch | USL8A | 0xed2d | USL8A | REALTEK | 8 | 4.0.6 | d1a8d7d9 |
| USW-Enterprise-24-PoE | switch | US624P | 0xeb38 | US624P | BROADCOM | 26 | 4.0.6 | d7458d4f |
| USW-Enterprise-48-PoE | switch | US648P | 0xeb28 | US648P | BROADCOM | 52 | 4.0.6 | 377cb41b |
| USW-Enterprise-8-PoE | switch | US68P | 0xed41 | US68P | MARVELL | 10 | 4.0.6 | 5931f835 |
| USW-EnterpriseXG-24 | switch | USXG24 | 0xeb29 | USXG24 | BROADCOM | 26 | 4.0.6 | 572c2e1f |
| USW-Flex | switch | USF5P | 0xed10 | USF5P | MEDIATEK | 5 | 4.0.6 | 1725ba05 |
| USW-Flex-2.5G-5 | switch | USWED35 | 0xed35 | USWED35 | ESPRESSIF | 5 | 1.1.0 | d3077372 |
| USW-Flex-2.5G-8 | switch | USWED36 | 0xed36 | USWED36 | ESPRESSIF | 10 | 1.1.0 | 20320111 |
| USW-Flex-2.5G-8-POE | switch | USWED37 | 0xed37 | USWED37 | ESPRESSIF | 10 | 1.1.0 | 241ff85d |
| USW-Flex-Mini | switch | USMINI | 0xed30 | USMINI | NUVOTON | 5 | 1.2.1 | b13610ef |
| USW-Flex-Mini | switch | USMINI2 | 0xed31 | USMINI2 | ESPRESSIF | 5 | 1.2.1 | e52b69d3 |
| USW-Flex-XG | switch | USFXG | 0xed40 | USFXG | MARVELL | 5 | 4.0.6 | 13071604 |
| USW-Industrial | switch | USC8P450 | 0xed04 | USC8P450 | MICROSEMI | 10 | 4.0.6 | 1a99c881 |
| USW-Industrial | switch | USWED05 | 0xed05 | USWED05 | REALTEK | 10 | 4.0.6 | 5e1f6779 |
| USW-Industrial-DIN-2.5G-8-PoE | switch | USWED9B | 0xed9b | – | – | 10 | 4.0.6 | 5653a6df |
| USW-Industrial-DIN-8 | switch | USWED98 | 0xed98 | USWED98 | REALTEK | 10 | 4.0.6 | ff14e8be |
| USW-Industrial-DIN-8-PoE | switch | USWED97 | 0xed97 | USWED97 | REALTEK | 10 | 4.0.6 | 4371a111 |
| USW-Leaf | switch | UDC48X6 | 0xf060 | UDC48X6 | NEPHOS | 54 | 4.0.6 | 5e7dc81c |
| USW-Lite-16-PoE | switch | USL16LPB | 0xed54 | USL16LPB | REALTEK | 16 | 4.0.6 | 33606a89 |
| USW-Lite-16-PoE | switch | USL16LP | 0xed26 | USL16LP | REALTEK | 16 | 4.0.6 | 8d084b12 |
| USW-Lite-16-PoE | switch | USWED06 | 0xed06 | USWED06 | REALTEK | 16 | 4.0.6 | e8ce157d |
| USW-Lite-8-PoE | switch | USL8LPB | 0xed55 | USL8LPB | REALTEK | 8 | 4.0.6 | 7a776f5a |
| USW-Lite-8-PoE | switch | USL8LP | 0xed2a | USL8LP | REALTEK | 8 | 4.0.6 | b6a7f692 |
| USW-LR-Switch-8-PoE | switch | USWED99 | 0xed99 | USWED99 | ESPRESSIF | 10 | 1.1.0 | 510a5b8b |
| USW-Mission-Critical | switch | USL8MP | 0xed2c | USL8MP | REALTEK | 9 | 4.0.6 | da39c065 |
| USW-Pro-24 | switch | US24PRO2 | 0xeb37 0xed57 | US24PRO2 | BROADCOM | 26 | 4.0.6 | b9cd00b8 |
| USW-Pro-24-PoE | switch | USLP24P | 0xed56 0xeb36 | USLP24P US24PRO | REALTEK | 26 | 4.0.6 | 95b82866 |
| USW-Pro-48 | switch | US48PRO2 | 0xeb68 0xed59 | US48PRO2 | BROADCOM | 52 | 4.0.6 | 11a0b2e2 |
| USW-Pro-48-PoE | switch | USLP48P | 0xed58 0xeb67 | USLP48P US48PRO | REALTEK | 52 | 4.0.6 | 4dd6c574 |
| USW-Pro-8-PoE | switch | USLP8P | 0xed5a | USLP8P | REALTEK | 10 | 4.0.6 | b5a1a302 |
| USW-Pro-Aggregation | switch | USAGGPRO | 0xeb27 | USAGGPRO | BROADCOM | 32 | 4.0.6 | ea344ef8 |
| USW-Pro-HD-24 | switch | USWED73 | 0xed73 | USWED73 | REALTEK | 28 | 4.0.6 | 36b3a33b |
| USW-Pro-HD-24-PoE | switch | USWED72 | 0xed72 | USWED72 | REALTEK | 28 | 4.0.6 | 6a903417 |
| USW-Pro-Max-16 | switch | USPM16 | 0xed71 | USPM16 | REALTEK | 18 | 4.0.6 | f5a6cec3 |
| USW-Pro-Max-16-PoE | switch | USPM16P | 0xed70 | USPM16P | REALTEK | 18 | 4.0.6 | 0e0b18c7 |
| USW-Pro-Max-24 | switch | USPM24 | 0xed5c | USPM24 | REALTEK | 26 | 4.0.6 | 103f79fc |
| USW-Pro-Max-24-PoE | switch | USPM24P | 0xed5b | USPM24P | REALTEK | 26 | 4.0.6 | c460c6a3 |
| USW-Pro-Max-48 | switch | USPM48 | 0xed5e | USPM48 | REALTEK | 52 | 4.0.6 | e037e69e |
| USW-Pro-Max-48-PoE | switch | USPM48P | 0xed5d | USPM48P | REALTEK | 52 | 4.0.6 | 6a66abd4 |
| USW-Pro-XG-10-PoE | switch | USWED77 | 0xed77 | USWED77 | REALTEK | 12 | 4.0.6 | 8c58d261 |
| USW-Pro-XG-24 | switch | USWED45 | 0xed45 | USWED45 | MARVELL | 26 | 4.0.6 | 9ef1cd6a |
| USW-Pro-XG-24-PoE | switch | USWED44 | 0xed44 | USWED44 | MARVELL | 26 | 4.0.6 | 7fbef028 |
| USW-Pro-XG-48 | switch | USWED43 | 0xed43 | USWED43 | MARVELL | 52 | 4.0.6 | 51449532 |
| USW-Pro-XG-48-PoE | switch | USWED42 | 0xed42 | USWED42 | MARVELL | 52 | 4.0.6 | 3b55a55e |
| USW-Pro-XG-8-PoE | switch | USWED76 | 0xed76 | USWED76 | REALTEK | 10 | 4.0.6 | 0f2b2b54 |
| USW-Pro-XG-Aggregation | switch | USWF003 | 0xf003 | USWF003 | MARVELL | 32 | 4.0.6 | 0beae2c1 |
| USW-Ultra | switch | USM8P | 0xed32 | USM8P | ESPRESSIF | 8 | 1.1.0 | 7be33fc1 |
| USW-Ultra-210W | switch | USM8P210 | 0xed34 | USM8P210 | ESPRESSIF | 8 | 1.1.0 | 738ad5ea |
| USW-Ultra-60W | switch | USM8P60 | 0xed33 | USM8P60 | ESPRESSIF | 8 | 1.1.0 | e90c8ce3 |
| USW-WAN | switch | USWED74 | 0xed74 | USWED74 | REALTEK | 4 | 4.0.6 | b61e6f51 |
| USW-WAN-RJ45 | switch | USWED75 | 0xed75 | USWED75 | REALTEK | 4 | 4.0.6 | 4d5292a5 |

## Other records

These are identification records. Use the local CSV or JSON for aliases and full UUIDs. No control profiles are proposed for these groups.

### Access hub (1)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| EAH-8 | Enterprise Access Hub | unifi-access | – | – | 0xec55 | – | 25c5e4f8 |

### Access point (12)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ACB-AC | airCube AC | airmax | – | – | 0xe8f8 | – | cdd9b268 |
| ACB-ISP | airCube ISP | airmax | – | – | 0xe8f7 | – | 3e9ea70f |
| LAP | airRouter | airmax | – | – | 0xe4a2 | – | acefd916 |
| LAP-120 | LAP-120 | airmax | – | – | 0xe8e5 | – | 0be40e6c |
| LAP-GPS | LiteAP GPS | airmax | – | – | – | – | 1ffde68f |
| LAP-HP | airRouter HP | airmax | – | – | 0xe4b2 | – | 4dc3ff1d |
| U7 Pro | Access Point U7 Pro | unifi-network | – | – | 0xa682 | – | 60ce0ae1 |
| UMA-D | Access Point Mesh Dual-Band Antenna | unifi-network | – | – | – | – | bec6fd7f |
| Wave-AP | Wave Access Point | wave | – | – | 0xac1b 0xae0a 0xdc9f 0xac14 0xac1a | – | 70b2cb9b |
| Wave-AP-Gen2 | Wave Access Point | wave | – | – | 0xac20 | – | 1774b68f |
| Wave-AP-Micro | Wave Micro | wave | – | – | 0xac16 | – | 733c150f |
| Wave-Pro | Wave Pro | wave | – | – | 0xac19 0xac18 | – | 3c2fc767 |

### Accessory (9)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ISO-BEAM | airFiber IsoBeam | airfiber | – | – | – | – | 8480486e |
| ISO-BEAM-620 | PowerBeam M5 620 | airmax | – | – | 0xe885 | – | 6a346df7 |
| RD-2G24 | airMAX 2.4 Ghz 24 | airmax | – | – | – | – | 3851292d |
| RD-3G26 | airMAX 3 Ghz 26 | airmax | – | – | – | – | 54983a14 |
| RD-5G30 | airMAX 5 Ghz 30 | airmax | – | – | – | – | d0af7b41 |
| RD-5G30-LW | airMAX RocketDish 5G30 LW | airmax | – | – | – | – | 5dc79a52 |
| RD-5G31-AC | airMAX RocketDish 5G31 AC | airmax | – | – | – | – | 18620a1e |
| RD-5G34 | airMAX 5 Ghz 34 | airmax | – | – | – | – | 876965e3 |
| UACC-AI-Pro-Enhancer | AI Pro Enhancer | unifi-protect | – | – | – | – | 746f33f5 |

### Alarm (3)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UP-Siren-PoE | Protect Siren PoE | unifi-protect | – | – | 0xae9c | – | 728df861 |
| USL-Siren-EU | SuperLink Siren | unifi-protect | – | – | 0xae9b | – | 2dd5e013 |
| USL-Siren-US | SuperLink Siren | unifi-protect | – | – | 0xae9a | – | 13b744d3 |

### Antenna (55)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AF-2G24-S45 | airFiber X 2G24-S45 Antenna | airfiber | – | – | – | – | af542e33 |
| AF-3G26-S45 | airFiber X 3G26-S45 Antenna | airfiber | – | – | – | – | 69cc6900 |
| AF-5G23-S45 | airFiber X 5G23-S45 Antenna | airfiber | – | – | – | – | 54581e83 |
| AF-5G30-S45 | airFiber X 5G30-S45 Antenna | airfiber | – | – | – | – | e5e0e3dd |
| AF-5G34-S45 | airFiber X 5G34-S45 Antenna | airfiber | – | – | – | – | 5e339e84 |
| AG-HP-2G16 | airGrid M2 HP 2G16 | airmax | – | – | 0xe242 | – | 9d795510 |
| AG-HP-2G20 | airGrid M2 HP 2G20 | airmax | – | – | 0xe252 | – | d2bb69c0 |
| AG-HP-5G23 | airGrid M5 HP | airmax | – | – | 0xe245 | – | 1104e6e0 |
| AG-HP-5G27 | airGrid M5 HP | airmax | – | – | 0xe255 | – | c8046127 |
| AG5 | airGrid M5 | airmax | – | – | 0xe215 0xe835 | – | ed61fb1c |
| AM-2G15-120 | airMAX Sector Antenna 2.4Ghz 15-120 | airmax | – | – | – | – | 62b0db15 |
| AM-2G19-90 | airMAX Sector Antenna 2.4Ghz 16-90 | airmax | – | – | – | – | dc1c2700 |
| AM-3G18-120 | airMAX Sector Antenna 3Ghz 18-120 | airmax | – | – | – | – | b0e87a13 |
| AM-5AC21-60 | airMAX AC Sector Antenna | airmax | – | – | – | – | 44d7fc0a |
| AM-5G16-120 | airMAX Sector Antenna 5Ghz 16-120 | airmax | – | – | – | – | 88dbf23a |
| AM-5G17-90 | airMAX Sector Antenna 5Ghz 17-90 | airmax | – | – | – | – | 647ed239 |
| AM-5G19-120 | airMAX Sector Antenna 5Ghz 19-120 | airmax | – | – | – | – | ab627777 |
| AM-5G20-90 | airMAX Sector Antenna 5Ghz 20-90 | airmax | – | – | – | – | 1d7842db |
| AM-9M13-120 | airMAX Sector Antenna  900Mhz | airmax | – | – | – | – | 8126471d |
| AMO-2G10 | airMAX Omni  2Ghz-10 | airmax | – | – | – | – | 25eee978 |
| AMO-2G13 | airMAX Omni  2.4Ghz-13 | airmax | – | – | – | – | 3625b85a |
| AMO-3G12 | airMAX Omni  3Ghz-12 | airmax | – | – | – | – | d1e25b63 |
| AMO-5G10 | airMAX Omni  5Ghz-10 | airmax | – | – | – | – | c5ced596 |
| AMO-5G13 | airMAX Omni  5Ghz-13 | airmax | – | – | – | – | 29072a8f |
| AP-5AC-90-HD | airPRISM HD Sector Antenna | airmax | – | – | – | – | 0c68c7bb |
| Horn-5-30 | airMAX Horn Antenna 5 30 | airmax | – | – | – | – | ef48926b |
| Horn-5-45 | airMAX Horn Antenna 5 45 | airmax | – | – | – | – | 0a11927e |
| Horn-5-60 | airMAX Horn Antenna 5 60 | airmax | – | – | – | – | 6e5934b6 |
| Horn-5-90 | airMAX Horn Antenna 5 90 | airmax | – | – | – | – | 339e7229 |
| N2B-13 | NanoBeam M2 13 | airmax | – | – | 0xe812 | – | 82fda072 |
| N5B-19 | NanoBeam M5 19 | airmax | – | – | 0xe825 | – | 8ce4d4b3 |
| NBE-2AC-13 | NanoBeam 2AC 13 | airmax | – | – | 0xe4f2 | – | 2df6587f |
| NBE-5AC | NanoBeam 5AC | airmax | – | – | 0xe3d7 0xe7fc | – | 28237e52 |
| NBE-5AC-16 | NanoBeam 5AC 16 | airmax | – | – | 0xe9f5 | – | 92933ebe |
| NBE-5AC-19 | NanoBeam 5AC 19 | airmax | – | – | 0xe4f5 | – | 8305b303 |
| NBE-M5-16 | NanoBeam M5 16 | airmax | – | – | 0xe815 | – | 69413918 |
| P5B-400-ISO | PowerBeam M5 400-ISO | airmax | – | – | 0xe6e5 | – | 459507ed |
| PBE-2AC-400 | PowerBeam 2AC 400 | airmax | – | – | 0xe3f2 | – | 31490975 |
| PBE-5AC | PowerBeam 5AC | airmax | – | – | 0xe3d6 | – | 2251cd35 |
| PBE-5AC-300 | PowerBeam 5AC 300 | airmax | – | – | 0xe3da | – | 75f76432 |
| PBE-5AC-300-ISO | PowerBeam 5AC 300 ISO | airmax | – | – | – | – | a8929f28 |
| PBE-5AC-400 | PowerBeam 5AC 400 | airmax | – | – | – | – | 0de2a23d |
| PBE-5AC-400-ISO | PowerBeam 5AC 400 ISO | airmax | – | – | – | – | 0f405d6a |
| PBE-5AC-500 | PowerBeam 5AC 500 | airmax | – | – | – | – | f4b48e4a |
| PBE-5AC-500-ISO | PowerBeam 5AC 500 ISO | airmax | – | – | 0xe3d5 | – | a2b3015b |
| PBE-5AC-500-ISO-Gen2 | airMAX PowerBeam 5AC ISO  Gen 2 | airmax | – | – | – | – | 38914e69 |
| PBE-5AC-620 | PowerBeam 5AC 620 | airmax | – | – | 0xe5f5 | – | fa38fde8 |
| PBE-5AC-ISO | PowerBeam 5AC ISO | airmax | – | – | – | – | 857e2bfe |
| PBE-M2-400 | PowerBeam M2 400 | airmax | – | – | – | – | 87b99658 |
| PBE-M5-300 | PowerBeam M5 300 | airmax | – | – | 0xe6f5 | – | bb2cdc74 |
| PBE-M5-300-ISO | PowerBeam M5 300-ISO | airmax | – | – | 0xe5e5 | – | 0927b326 |
| PBE-M5-400 | PowerBeam M5 400 | airmax | – | – | 0xe7f5 | – | e55e3052 |
| PBE-M5-400-ISO | airMAX PowerBeam M5 400-ISO | airmax | – | – | – | – | 44856a0a |
| U5G-EU | U5G Backup | unifi-network | umbb | UMBBE634 | 0xe634 | UMBBE634 | 64935368 |
| U5G-US | U5G Backup | unifi-network | umbb | UMBBE633 | 0xe633 | UMBBE633 | e6e7188e |

### Audio (12)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UACC-In-Ceiling-Speaker | In Ceiling Speaker | unifi-network | – | – | – | – | 869556c8 |
| UACC-In-Wall-Speaker | In Wall Speaker | unifi-network | – | – | – | – | 518ab581 |
| UC-Cast | Display Cast | unifi-connect | – | – | 0xef90 | – | b29bcbf8 |
| UC-Cast-Lite | Display Cast Lite | unifi-connect | – | – | – | – | e9cda15e |
| UC-Cast-Pro | Display Cast Pro | unifi-connect | – | – | 0xef92 | – | 2e03ed2b |
| UP-AI-Horn-Speaker | Protect AI Horn Speaker | unifi-protect | – | – | 0xda22 | – | cdb9f66a |
| UP-AI-Horn-Speaker-B | Protect AI Horn Speaker | unifi-protect | – | – | 0xda30 | – | 1e7bb998 |
| UP-AI-Speaker | Protect AI Speaker | unifi-protect | – | – | 0xda32 | – | 67e38e75 |
| UPL-Amp-B | PowerAmp | apollo | – | – | 0xaa03 | – | 5e55ffac |
| UPL-Amp-W | PowerAmp | apollo | – | – | 0xaa03 | – | 0abb9d9b |
| UPL-Port-B | Play Audio Port | apollo | – | – | 0xaa04 | – | e201f56d |
| UPL-Port-W | Play Audio Port | apollo | – | – | 0xaa05 | – | d594a638 |

### Bridge (18)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| EAVBRIDGE | EAV Bridge | unifi-network | uav | UAVAA06 | 0xaa06 | UAVAA06 | 6d55d4ac |
| IS-5AC | ISO Station 5AC | airmax | – | – | 0xe7f7 | – | a5312be1 |
| IS-M5 | ISO Station M5 | airmax | – | – | 0xe7f8 | – | c6cbad8c |
| NB2 | NanoBridge M2 | airmax | – | – | 0xe232 | – | dca17da4 |
| NB3 | NanoBridge M3 | airmax | – | – | 0xe243 | – | 25e388d0 |
| NB9 | NanoBridge M900 | airmax | – | – | 0xe239 | – | a4ca73db |
| NBM365 | NanoBridge M365 | airmax | – | – | 0xe233 | – | 1656bf8b |
| NBM5 | NanoBridge M5 | airmax | – | – | 0xe235 0xe2b5 | – | 2c9819a5 |
| P36 | PowerBridge M365 | airmax | – | – | 0xe1a3 | – | 3b0f7a62 |
| PB3 | PowerBridge M3 | airmax | – | – | 0xe2a3 | – | 2acc02cb |
| PB5 | PowerBridge M5 | airmax | – | – | 0xe1a5 | – | 01057710 |
| PBM10 | PowerBridge M10 | airmax | – | – | 0xe110 | – | 3eb5a16a |
| UBB | Building Bridge | unifi-network | ubb | UBB | 0xdc98 0xdcb6 | UBB | 0a849b7d |
| UBB-XG | Building Bridge XG | unifi-network | ubb | UBBXG | 0xdd12 | UBBXG | 97ea9c85 |
| UDB | Device Bridge | unifi-network | uacc | UACCMPOEAF | 0xdcb4 | UACCMPOEAF | d1106e2b |
| UDB-IoT | Device Bridge IoT | unifi-network | uacc | UACCEA03 | 0xea03 | UACCEA03 | 9ec8f657 |
| UDB-Pro | Device Bridge Pro | unifi-network | udb | UDB | 0xe801 | UDB | bd858860 |
| UDB-Pro-Sector | Device Bridge Pro Sector | unifi-network | udb | UDBE802 | 0xe802 | UDBE802 | 7e5ece13 |

### Camera (80)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AirCam-Mini | airCam Mini | unifi-protect | – | – | – | – | 5b5059ce |
| UVC-AI-360 | Camera AI 360 | unifi-protect | – | – | 0xa5a0 | – | 14612913 |
| UVC-AI-360-White | Camera AI 360 | unifi-protect | – | – | 0xa5a0 | – | 0dd94069 |
| UVC-AI-Bullet | Camera AI Bullet | unifi-protect | – | – | 0xa5a2 | – | 714844ad |
| UVC-AI-Dome | Camera AI Dome | unifi-protect | – | – | 0xa5a5 | – | 7f80dcbe |
| UVC-AI-Dome-Black | Camera AI Dome | unifi-protect | – | – | 0xa5a5 | – | de44adc8 |
| UVC-AI-DSLR | Camera AI DSLR | unifi-protect | – | – | 0xa5b0 | – | ae4194d1 |
| UVC-AI-LPR | Camera AI LPR | unifi-protect | – | – | 0xa5a7 | – | b39d2b64 |
| UVC-AI-MS-2-W | Camera AI MS 2 | unifi-protect | – | – | 0xb016 | – | c3929f8e |
| UVC-AI-MS-4-B | Camera AI MS 4 | unifi-protect | – | – | 0xb001 | – | f6fd0136 |
| UVC-AI-MS-4-W | Camera AI MS 4 | unifi-protect | – | – | 0xb000 | – | c8b57f7d |
| UVC-AI-Pro | Camera AI Pro | unifi-protect | – | – | 0xa5a4 | – | 7a81cc83 |
| UVC-AI-Pro-White | Camera AI Pro | unifi-protect | – | – | – | – | 67e6e8bd |
| UVC-AI-PTZ | Camera AI PTZ Industrial | unifi-protect | – | – | 0xa065 | – | c372be87 |
| UVC-AI-PTZ-Black | Camera AI PTZ Industrial | unifi-protect | – | – | 0xa604 | – | 11c83b11 |
| UVC-AI-PTZ-Precision-B | Camera AI PTZ Precision | unifi-protect | – | – | 0xa067 | – | 0f6888fc |
| UVC-AI-PTZ-Precision-W | Camera AI PTZ Precision | unifi-protect | – | – | 0xa066 | – | 6e3df585 |
| UVC-AI-Theta | Camera AI Theta | unifi-protect | – | – | 0xa5a3 | – | e20e3e46 |
| UVC-AI-Turret | Camera AI Turret | unifi-protect | – | – | 0xa5a6 | – | a2c5915b |
| UVC-AI-Turret-Black | Camera AI Turret | unifi-protect | – | – | 0xa5a6 | – | 13e54a7f |
| UVC-Dome | Camera G2 Dome | unifi-protect | – | – | 0xa525 | – | 4803f566 |
| UVC-Doorbell-Lite | Camera Doorbell Lite | unifi-protect | – | – | 0xa061 | – | f6f2ffc6 |
| UVC-Doorbell-Lite-W | Camera Doorbell Lite | unifi-protect | – | – | 0xa062 | – | 7934f9c8 |
| UVC-G2-Bullet | Camera G2 Bullet | unifi-protect | – | – | 0xa524 | – | 9d40ad12 |
| UVC-G3-AF | Camera G3 AF | unifi-protect | – | – | – | – | 38d3fc52 |
| UVC-G3-Bullet | Camera G3 Bullet | unifi-protect | – | – | – | – | 1ebed7f4 |
| UVC-G3-Dome | Camera G3 Dome | unifi-protect | – | – | – | – | e8006f66 |
| UVC-G3-FLEX | Camera G3 Flex | unifi-protect | – | – | 0xa534 | – | 2e6d8087 |
| UVC-G3-INS | Camera G3 Instant | unifi-protect | – | – | 0xa590 | – | 588282eb |
| UVC-G3-Micro | Camera G3 Micro | unifi-protect | – | – | 0xa552 | – | 921e4d7c |
| UVC-G3-Mini | Camera G3 Mini | unifi-protect | – | – | – | – | 37bb2286 |
| UVC-G3-PRO | Camera G3 Pro | unifi-protect | – | – | 0xa532 | – | 37b78600 |
| UVC-G4 Doorbell Pro | G4 Doorbell Pro | unifi-protect | – | – | 0xa574 | – | ae230ee8 |
| UVC-G4 Doorbell Pro PoE | G4 Doorbell Pro PoE | unifi-protect | – | – | – | – | 56f0bda0 |
| UVC-G4 Doorbell Pro PoE | G4 Doorbell Pro PoE | unifi-protect | – | – | 0xa575 | – | ea1ad15d |
| UVC-G4 Doorbell Pro White | G4 Doorbell Pro | unifi-protect | – | – | – | – | 735b0130 |
| UVC-G4-Bullet | Camera G4 Bullet | unifi-protect | – | – | 0xa572 | – | 137d6537 |
| UVC-G4-Dome | Camera G4 Dome | unifi-protect | – | – | 0xa573 | – | 3e98a520 |
| UVC-G4-Doorbell | G4 Doorbell | unifi-protect | – | – | 0xa571 | – | f56733df |
| UVC-G4-INS | Camera G4 Instant | unifi-protect | – | – | 0xa595 | – | 81bddd15 |
| UVC-G4-PRO | Camera G4 Pro | unifi-protect | – | – | 0xa563 | – | fc65bd1c |
| UVC-G4-PTZ | Camera G4 PTZ | unifi-protect | – | – | 0xa564 | – | e7365bb1 |
| UVC-G5-Bullet | Camera G5 Bullet | unifi-protect | – | – | 0xa591 | – | 65ea9a34 |
| UVC-G5-Dome | Camera G5 Dome | unifi-protect | – | – | 0xa592 | – | 9185f35a |
| UVC-G5-Dome-Ultra | Camera G5 Dome Ultra | unifi-protect | – | – | – | – | 2417e07f |
| UVC-G5-Dome-Ultra-B | Camera G5 Dome Ultra | unifi-protect | – | – | 0xa59d | – | 55bb4883 |
| UVC-G5-Flex | Camera G5 Flex | unifi-protect | – | – | 0xa593 | – | b1f6f1bb |
| UVC-G5-Pro | Camera G5 Pro | unifi-protect | – | – | 0xa598 | – | 878073eb |
| UVC-G5-PTZ | Camera G5 PTZ | unifi-protect | – | – | – | – | 670b4c22 |
| UVC-G5-PTZ-Black | Camera G5 PTZ | unifi-protect | – | – | 0xa59b | – | 86126ae2 |
| UVC-G5-Turret-Ultra | Camera G5 Turret Ultra | unifi-protect | – | – | – | – | 127e181e |
| UVC-G5-Turret-Ultra-B | Camera G5 Turret Ultra | unifi-protect | – | – | 0xa59c | – | 0b84c85c |
| UVC-G6-180 | Camera G6 180 | unifi-protect | – | – | 0xa60d | – | c4795989 |
| UVC-G6-180-B | Camera G6 180 | unifi-protect | – | – | 0xa60e | – | 14db3f40 |
| UVC-G6-Bullet-B | Camera G6 Bullet | unifi-protect | – | – | 0xa06a | – | e8604c0a |
| UVC-G6-Bullet-W | Camera G6 Bullet | unifi-protect | – | – | 0xa600 | – | 225a9089 |
| UVC-G6-Dome-B | Camera G6 Dome | unifi-protect | – | – | 0xa06c | – | 8410ed38 |
| UVC-G6-Dome-W | Camera G6 Dome | unifi-protect | – | – | 0xa602 | – | bc28bf57 |
| UVC-G6-Edge-Bullet | Camera G6 Edge Bullet | unifi-protect | unvr | G6EDGEBULLET | 0xb014 | – | 5006fb4f |
| UVC-G6-Edge-Dome | Camera G6 Edge Dome | unifi-protect | unvr | G6EDGEDOME | 0xb010 | – | 3cabd907 |
| UVC-G6-Edge-Turret | Camera G6 Edge Turret | unifi-protect | unvr | G6EDGETURRET | 0xb012 | – | 483295b7 |
| UVC-G6-Entry | Camera G6 Entry | unifi-protect | – | – | 0xa063 | – | 6a2cdf63 |
| UVC-G6-INS-W | Camera G6 Instant | unifi-protect | – | – | 0xa603 | – | 88d3958f |
| UVC-G6-Mini-Dome-B | Camera G6 Mini Dome | unifi-protect | – | – | 0xa06f | – | 3b2fbba8 |
| UVC-G6-Mini-Dome-W | Camera G6 Mini Dome | unifi-protect | – | – | 0xa06e | – | 2648305a |
| UVC-G6-Pro-360-B | Camera G6 Pro 360 | unifi-protect | – | – | 0xa060 | – | c200a04b |
| UVC-G6-Pro-360-W | Camera G6 Pro 360 | unifi-protect | – | – | 0xa60f | – | 369bf92d |
| UVC-G6-Pro-Bullet-B | Camera G6 Pro Bullet | unifi-protect | – | – | 0xa608 | – | c527f72b |
| UVC-G6-Pro-Bullet-W | Camera G6 Pro Bullet | unifi-protect | – | – | 0xa607 | – | d7f73f73 |
| UVC-G6-Pro-Dome-B | Camera G6 Pro Dome | unifi-protect | – | – | 0xa60c | – | 8f293f1d |
| UVC-G6-Pro-Dome-W | Camera G6 Pro Dome | unifi-protect | – | – | 0xa60b | – | 82b19a48 |
| UVC-G6-Pro-Entry | Camera G6 Pro Entry | unifi-protect | – | – | 0xa06d | – | b7f6ee15 |
| UVC-G6-Pro-Turret-B | Camera G6 Pro Turret | unifi-protect | – | – | 0xa60a | – | b0c268c5 |
| UVC-G6-Pro-Turret-W | Camera G6 Pro Turret | unifi-protect | – | – | 0xa609 | – | b1836d1f |
| UVC-G6-PTZ | Camera G6 PTZ | unifi-protect | – | – | 0xa605 | – | ddc15491 |
| UVC-G6-PTZ-B | Camera G6 PTZ | unifi-protect | – | – | 0xa606 | – | 09d606c8 |
| UVC-G6-Turret-B | Camera G6 Turret | unifi-protect | – | – | 0xa06b | – | 8b3d4a25 |
| UVC-G6-Turret-W | Camera G6 Turret | unifi-protect | – | – | 0xa601 | – | ac425d6d |
| UVC-Micro | Camera Micro | unifi-protect | – | – | 0xa526 | – | 85035bdb |
| UVC-Pro | Camera G2 Pro | unifi-protect | – | – | 0xa521 | – | 8e5283fa |

### Card reader (17)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UA-G2 | G2 Reader | unifi-access | – | – | 0xec4d | – | ec46ada5 |
| UA-G2-Black | G2 Reader | unifi-access | – | – | 0xec4d | – | 6b92c854 |
| UA-G2-Pro | G2 Reader Pro | unifi-access | – | – | 0xec5e | – | d971fee4 |
| UA-G2-Pro-Black | G2 Reader Pro | unifi-access | – | – | 0xec5e | – | 002d9f59 |
| UA-G3 | G3 Reader | unifi-access | – | – | 0xec8a | – | 9c016e33 |
| UA-G3-B | G3 Reader | unifi-access | – | – | 0xec8a | – | ac46159c |
| UA-G3-Fingerprint-B | G3 Fingerprint | unifi-access | – | – | 0xec92 | – | 6b1383a8 |
| UA-G3-Fingerprint-W | G3 Fingerprint | unifi-access | – | – | 0xec91 | – | ca9a3d45 |
| UA-G3-Flex | G3 Reader Flex | unifi-access | – | – | 0xec8b | – | ce188433 |
| UA-G3-Flex-B | G3 Reader Flex | unifi-access | – | – | 0xec8b | – | a2eefaa1 |
| UA-G3-Intercom | G3 Intercom | unifi-access | – | – | 0xec68 | – | c175b3b4 |
| UA-G3-Pro | G3 Reader Pro | unifi-access | – | – | 0xec66 | – | 6e1f6943 |
| UA-G3-Pro-B | G3 Reader Pro | unifi-access | – | – | 0xec67 | – | 9a6fb05e |
| UA-Pro | Reader Pro | unifi-access | – | – | 0xec5f | – | ac32b5ba |
| UA-Reader-Lite | Reader Lite | unifi-access | – | – | 0xec31 | – | c7b9837d |
| UA-Retrofit-Reader-Fingerprint-B | Retrofit Reader Fingerprint | unifi-access | – | – | 0xec94 | – | 39319998 |
| UA-Ultra | Access Ultra | unifi-access | – | – | 0xec84 | – | 27678d89 |

### Chime (2)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UP-Chime | Protect WiFi Chime | unifi-protect | – | – | 0xab12 | – | a7d619f8 |
| UP-Chime-PoE | Protect Chime PoE | unifi-protect | – | – | 0xab14 | – | 20c4be2f |

### Console (34)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CLOUD-CONSOLE | Official Hosting | unifi-network | – | – | 0xea00 | – | 164dc6af |
| EF-Core | Enterprise Firewall Core | unifi-network | udm | UDMEA4B | 0xea4b | UDMEA4B | 49ac41a0 |
| EFG | Enterprise Firewall | unifi-network | udm | UDMENT | 0xea3d | UDMENT | 8c4c9229 |
| ENVR | Enterprise Network Video Recorder | unifi-protect | unvr | ENVR | 0xea3f | – | e97640c1 |
| ENVR-Core | Enterprise Network Video Recorder Core | unifi-protect | unvr | ENVR-Core | 0xda28 | – | 85a45409 |
| NVR | Network Video Recorder | unifi-protect | – | – | 0xea1a | – | 7983cd58 |
| UAS-XG | Application Server XG | unifi-network | uas | UASXG | – | – | c558246f |
| UCG-Fiber | Cloud Gateway Fiber | unifi-network | udm | UDMA6A8 | 0xa6a8 | UDMA6A8 | 12f7ca2c |
| UCG-Industrial | Cloud Gateway Industrial | unifi-network | udm | UDMA6AD | 0xa6ad | UDMA6AD | 02ac6569 |
| UCG-Max | Cloud Gateway Max | unifi-network | udm | UCGMAX | 0xa69a | UCGMAX | 1801931d |
| UCG-Ultra | Cloud Gateway Ultra | unifi-network | udm | UDRULT | 0xa678 | UDRULT | d15a9f5a |
| UDM | Dream Machine | unifi-network | udm | UDM | 0xea11 | UDM | 142cd194 |
| UDM-Beast | Dream Machine Beast | unifi-network | udm | UDMEA4C | 0xea4c | UDMEA4C | 28263ecb |
| UDM-Pro | Dream Machine Pro | unifi-network | udm | UDMPRO | 0xea15 | UDMPRO | 1812513c |
| UDM-Pro-Max | Dream Machine Pro Max | unifi-network | udm | UDMPROMAX | 0xea32 | UDMPROMAX | 40ae7055 |
| UDM-SE | Dream Machine Special Edition | unifi-network | udm | UDMPROSE | 0xea2c | UDMPROSE | e85485da |
| UDR | Dream Router | unifi-network | udm | UDR | 0xeccc | UDR | 93503494 |
| UDR-5G-Max | Dream Router 5G Max | unifi-network | udm | UDMA6B9 | 0xa6b9 | UDMA6B9 | af587f48 |
| UDR7 | Dream Router 7 | unifi-network | udm | UDMA67A | 0xa67a | UDMA67A | e06fdc4f |
| UDW | Dream Wall | unifi-network | udm | UDW | 0xea2a | UDW | 3904d899 |
| UISP-Console | UISP Console | unifi-network | – | – | 0xee6a | – | ea399acc |
| UNKNOWN-CONSOLE | Unknown Console | unknown | – | – | – | – | 2fe994cd |
| UNVR | Network Video Recorder | unifi-protect | unvr | UNVR4 | 0xea16 | – | f0eeb243 |
| UNVR-G2 | Network Video Recorder Gen 2 | unifi-protect | unvr | UNVREA68 | 0xea68 | – | dc389978 |
| UNVR-G2-Pro | Network Video Recorder Gen 2 Pro | unifi-protect | unvr | UNVREA69 | 0xea69 | – | 0c9f9d04 |
| UNVR-Instant | Network Video Recorder Instant | unifi-protect | unvr | UNVRINS | 0xea61 | – | 832c8ef2 |
| UNVR-Pro | Network Video Recorder Pro | unifi-protect | unvr | UNVRPRO | 0xea20 | – | 73a1d73d |
| UX | Express | unifi-network | udm | UX | 0xa667 | UX | 30140cf8 |
| UX7 | Express 7 | unifi-network | udm | UDMA69B | 0xa69b | UDMA69B | 642916c5 |
| UXG-Enterprise | Gateway Enterprise | unifi-network | uxg | UXGENT | 0xea3e 0xea29 | UXGENT | e567a449 |
| UXG-Fiber | Gateway Fiber | unifi-network | uxg | UXGA6AA | 0xa6aa | UXGA6AA | 8767809f |
| UXG-Lite | Gateway Lite | unifi-network | uxg | UXG | 0xa677 | UXG | 06112bf7 |
| UXG-Max | Gateway Max | unifi-network | uxg | UXGB | 0xa690 | UXGB | dac2c752 |
| UXG-Pro | Gateway Pro | unifi-network | uxg | UXGPRO | 0xea19 0xb084 | UXGPRO | c18d6e40 |

### Control (22)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| EP-6P | EdgeMAX EdgePoint R6 | edgemax | – | – | – | – | b0b3a9e1 |
| M2M | mPort | mfi | – | – | 0xe622 | – | 693fcee9 |
| SM-SP-40 | SunMAX SolarPoint | sunmax | – | – | 0xaa20 | – | 7f197515 |
| SM-SW-40 | SunMAX SolarSwitch | sunmax | – | – | 0xaa21 | – | 3afaf2e8 |
| UA-Elevator | Elevator Hub | unifi-access | – | – | 0xec3b | – | c10ad8b6 |
| UA-Hub | Access Hub | unifi-access | – | – | 0xec36 | – | 0d61e9d3 |
| UA-Hub-Door | Door Hub | unifi-access | – | – | 0xec42 | – | d10c347c |
| UA-Hub-Door-Mini | Door Hub Mini | unifi-access | – | – | 0xec89 | – | 4ae14b68 |
| UA-Hub-Gate | Gate Hub | unifi-access | – | – | 0xec46 | – | 6658a780 |
| UA-Retrofit-Hub-2 | Retrofit Hub 2 | unifi-access | – | – | 0xec8c | – | 756721a7 |
| UA-Retrofit-Reader-B | Retrofit Reader | unifi-access | – | – | 0xec8e | – | eda94e95 |
| UA-Retrofit-Reader-Fingerprint-W | Retrofit Reader Fingerprint | unifi-access | – | – | 0xec93 | – | 26485ca1 |
| UA-Retrofit-Reader-W | Retrofit Reader | unifi-access | – | – | 0xec8d | – | d314239c |
| UDIM-AC | Dimmer Switch AC | unifi-connect | – | – | 0xec08 | – | 3a3872c0 |
| UDIM-AC-OLD | Dimmer Switch AC | unifi-led | – | – | 0xec04 | – | a7a5a655 |
| UDIM-AT | Dimmer Switch AT | unifi-connect | – | – | 0xec06 | – | a4281475 |
| UDIM-AT-OLD | Dimmer Switch AT | unifi-led | – | – | 0xec02 | – | bd75e87a |
| UP-AI-Key | AI Key | unifi-protect | – | – | 0xa5f0 | – | 31c6af21 |
| USL-Button-EU | SuperLink Button | unifi-protect | – | – | 0xaea0 | – | e68a4739 |
| USL-Button-US | SuperLink Button | unifi-protect | – | – | 0xae9f | – | 8f9b6d7f |
| USL-Relay-EU | SuperLink Relay | unifi-protect | – | – | 0xae99 | – | 1d92ad27 |
| USL-Relay-US | SuperLink Relay | unifi-protect | – | – | 0xae98 | – | dd7bafb1 |

### Doorlock (1)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UP-DoorLock | Protect Door Lock | unifi-protect | – | – | 0xa941 0xa911 | – | f9405710 |

### Gateway (13)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AGW | airGateway | airmax | – | – | 0xe4c2 | – | 19b690bb |
| AGW-Installer | airGateway Pro Installer | airmax | – | – | 0xe4d7 0xe4c8 | – | a079d6e5 |
| AGW-LR | airGateway LR | airmax | – | – | 0xe4d2 | – | 1ed6a2b4 |
| AGW-Pro | airGateway Pro | airmax | – | – | 0xe4c7 | – | 70ed55d6 |
| UGW8 | USG Pro | unifi-network | ugw | UGW8 | 0xee31 | UGW8 | 5418881a |
| USG | Security Gateway | unifi-network | ugw | UGWHD4 | – | – | f3c83eb7 |
| USG-3P | Security Gateway 3P | unifi-network | ugw | UGW3 | 0xee21 | UGW3 | aca62980 |
| USG-PRO-4 | Security Gateway Pro | unifi-network | ugw | UGW4 | 0xee32 | UGW4 | f5e4600c |
| USG-XG-8 | Security Gateway XG 8 | unifi-network | ugw | UGWXG | 0xee33 | UGWXG | 43973cc0 |
| USL-G2-Gateway-HA-EU | SuperLink G2 Gateway HA | unifi-protect | – | – | 0xae9e | – | 4b5f5711 |
| USL-G2-Gateway-HA-US | SuperLink G2 Gateway HA | unifi-protect | – | – | 0xae9d | – | 5adb434c |
| USL-Gateway-EU | SuperLink Gateway | unifi-protect | – | – | 0xae91 | – | 56bb6ccf |
| USL-Gateway-US | SuperLink Gateway | unifi-protect | – | – | 0xae90 | – | 3a954d4c |

### Intercom (3)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UA-Intercom | Intercom | unifi-access | – | – | 0xec64 | – | 3db5fcdb |
| UA-Intercom-Viewer | Intercom Viewer | unifi-access | – | – | 0xec65 | – | b4b0c86c |
| UA-Intercom-Viewer-B | Intercom Viewer | unifi-access | – | – | – | – | c90e226d |

### Light (5)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ULED-AC | LED Panel AC | unifi-connect | – | – | 0xec0c | – | 647adc05 |
| ULED-AC-OLD | LED Panel AC | unifi-led | – | – | 0xec03 | – | 7a070ae2 |
| ULED-AT | LED Panel AT | unifi-connect | – | – | 0xec05 | – | 31aa5696 |
| ULED-AT-OLD | LED Panel AT | unifi-led | – | – | 0xec01 | – | 0ee2450a |
| UP-FloodLight | Protect Floodlight | unifi-protect | – | – | – | – | 2661e603 |

### Mesh point (8)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AFi-ALN-P | AmpliFi Alien Mesh point | amplifi | – | – | 0xda12 | – | 1d75212e |
| AFi-INS-P | AmpliFi Instant Mesh Point | amplifi | – | – | 0xe9f9 | – | f73ebb97 |
| AFi-Mesh | AmpliFi Mesh WiFi System | amplifi | – | – | – | – | 2e4b5d13 |
| AFi-Mesh-G | AmpliFi Mesh WiFi System Gamer's Edition | amplifi | – | – | – | – | f1d0ff5b |
| AFi-P | AmpliFi HD Mesh Point | amplifi | – | – | 0xea22 | – | 50ffc259 |
| AFi-P-G | AmpliFi HD Mesh Point | amplifi | – | – | 0xea27 | – | c1bf095f |
| AFi-P-HD | AmpliFi HD Mesh Point | amplifi | – | – | 0xea24 | – | ef0a57ad |
| AFi-P-LR | AmpliFi HD Mesh Point | amplifi | – | – | 0xea23 | – | c757f0b2 |

### Modem (5)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UCI | Cable Internet | unifi-network | uci | UCI | 0xed60 | UCI | f0290a73 |
| UF-LOCO | Fiber Loco | ufiber | – | – | – | – | 9c1ea77e |
| UF-Nano | Fiber Nano | ufiber | – | – | – | – | b204f2f8 |
| UF-WiFi | Fiber WiFi | ufiber | – | – | 0xeec4 | – | f24468bb |
| UISP-LTE | UISP LTE | uisp | – | – | 0xdca2 0xdca3 | – | 4eab393c |

### Nas (8)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ENAS | Enterprise NAS | unifi-drive | unas | UNASEA64 | 0xea64 | – | 84a8ef25 |
| UNAS-2-B | UNAS 2 | unifi-drive | unas | UNAS2B | 0xea72 | – | 6784d49d |
| UNAS-2-W | UNAS 2 | unifi-drive | unas | UNAS2W | 0xea62 | – | 44ec01d7 |
| UNAS-4-B | UNAS 4 | unifi-drive | unas | UNASEA66 | 0xea66 | – | 3526d6c3 |
| UNAS-4-W | UNAS 4 | unifi-drive | unas | UNASEA65 | 0xea65 | – | 7af9965e |
| UNAS-Pro | UNAS Pro | unifi-drive | unas | UNASPRO | 0xea51 | – | 894e86f4 |
| UNAS-Pro-4 | UNAS Pro 4 | unifi-drive | unas | UNASEA67 | 0xea67 | – | 9e887346 |
| UNAS-Pro-8 | UNAS Pro 8 | unifi-drive | unas | UNASEA63 | 0xea63 | – | e556b288 |

### Network server host (9)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CK-Enterprise | CloudKey Enterprise | unifi-network | uck | UCKENT | 0xe990 | – | 8dc148ad |
| SELF-HOSTED-NETWORK-SERVER | Self Hosted Network Server | unifi-network | – | – | – | – | 94584a8c |
| UC-CK | CloudKey | unifi-network | – | – | 0xe930 | – | 9216317d |
| UCK | CloudKey | unifi-network | uck | UCK-v3 | – | – | 3fadd594 |
| UCK-G2 | CloudKey | unifi-network | uck | UCKG2 | 0xe960 | – | 180a4f60 |
| UCK-G2-Black | CloudKey | unifi-network | – | – | – | – | 215bdc21 |
| UCK-G2-PLUS | CloudKey+ | unifi-network | uck | UCKP | 0xe970 | – | ed67d43e |
| UCK-G2-SSD | CloudKey+ | unifi-network | – | – | 0xe970 | – | 9c054512 |
| UOSSERVER | UOS Server | unifi-network | – | – | 0xae01 | – | c4999318 |

### Olt (3)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UISP-FIBER-OLT-XGS | Fiber OLT XGS | ufiber | – | – | 0xeec7 | – | e8f3a188 |
| UISP-FIBER-XG | Fiber XG | ufiber | – | – | 0xeec8 | – | 1f3348ef |
| UISP-FIBER-XGS | Fiber XGS | ufiber | – | – | 0xeec9 | – | 61e273d6 |

### Phone (12)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UTP-Flex | Phone Flex | unifi-talk | – | – | – | – | 0908bf26 |
| UTP-G3-Touch-Enterprise | Phone G3 Touch Enterprise | unifi-talk | – | – | 0xefbc | – | 1cf7f568 |
| UTP-G3-Touch-Pro | Phone G3 Touch Pro | unifi-talk | – | – | 0xefbb | – | 455e8d94 |
| UTP-G3-Wall | Phone G3 Touch Wall | unifi-talk | – | – | 0xefba | – | b77224d4 |
| UTP-Touch | Phone Touch | unifi-talk | – | – | 0xef82 | – | bbd99e34 |
| UTP-Touch-White | Phone Touch White | unifi-talk | – | – | 0xef13 | – | 13e34d04 |
| UTP-TouchMax | Phone Touch Max | unifi-talk | – | – | 0xef0e | – | 345312ac |
| UTP-TouchMax-White | Phone Touch Max White | unifi-talk | – | – | 0xef14 | – | a5e6abcc |
| UVP | Talk Phone | unifi-talk | uph | UP5c | 0xef0c | – | 26f4c920 |
| UVP-Executive | Phone Executive | unifi-talk | uph | UP7c | 0xef04 | – | ea3363e5 |
| UVP-Pro | Phone Professional | unifi-talk | uph | UP5tc | 0xef03 | – | 069cb01b |
| UVP-X | Talk Phone X | unifi-talk | uph | UP4 | – | – | 3becafbc |

### Power supply (26)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AFi-PB | AmpliFi PowerBox | amplifi | – | – | 0xe67b | – | 1377b26b |
| AFi-SP | AmpliFi SmartPlug | amplifi | – | – | 0xee71 | – | 790e4c4f |
| EP-24V-72W | EdgePower 24V 72W | edgemax | – | – | 0xeef2 | – | 36655d88 |
| EP-54V-150W | EdgePower 54V 150W | edgemax | – | – | 0xeef1 | – | d0c26d5d |
| EP-54V-72W | EdgePower 54V 72W | edgemax | – | – | 0xeef3 | – | f9024342 |
| IWO2U | In-Wall Outlet | mfi | – | – | – | – | 7d488df7 |
| mFI-MPW-BK | mFI In-Wall Outlet Black | mfi | – | – | – | – | fdc871d5 |
| P1E | mPower mini | mfi | – | – | 0xe651 | – | dd59a9b9 |
| P1U | mPower mini | mfi | – | – | 0xe641 | – | 77eddb39 |
| P3E | mPower | mfi | – | – | 0xe653 | – | 783e1e7e |
| P3U | mPower | mfi | – | – | 0xe643 | – | a652cf80 |
| P6E | mPower Pro | mfi | – | – | – | – | 6dccd067 |
| P8U | mPower Pro | mfi | – | – | 0xe648 | – | ddd962fc |
| POE-24-AF5X | airFiber 5X | airfiber | – | – | – | – | 54ae1d12 |
| UC-EV-Station | EV Station | unifi-connect | – | – | 0xefa0 | – | 3518a51f |
| UC-EV-Station-Lite | EV Station Lite | unifi-connect | – | – | 0xa6a0 | – | 55f7bbe2 |
| UC-EV-Station-Lite-EU | EV Station Lite EU | unifi-connect | – | – | 0xa6a7 | – | 35bc2f41 |
| UC-EV-Station-Pro | EV Station Pro | unifi-connect | – | – | 0xefa2 | – | 500e118a |
| UC-EV-Station-Pro-EU | EV Station Professional | unifi-connect | – | – | 0xefa1 | – | 30608a87 |
| UISP-P | UISP Power | uisp | – | – | 0xee5a | – | 1d7d6c04 |
| UISP-P-Pro | UISP Power Pro | uisp | – | – | 0xee5b | – | 9b0f94cd |
| UPS-2U-Pro-EU | UPS 2U Pro | unifi-network | usp | USPDA2C | 0xda2c | USPDA2C | c65cf5e1 |
| UPS-2U-Pro-US | UPS 2U Pro | unifi-network | usp | USPDA2B | 0xda2b | USPDA2B | 0d4330d4 |
| USP-PDU-Pro-AU | Power Distribution Pro | unifi-network | – | – | 0xed47 | – | 07702a76 |
| USP-PDU-Pro-EU | Power Distribution Pro | unifi-network | usp | USPED18 | 0xed18 | USPED18 | 8b97efdb |
| USP-PDU-Pro-UK | Power Distribution Pro | unifi-network | – | – | 0xed46 | – | 6abb33dc |

### Radio (72)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AF-11FX | airFiber 11FX | airfiber | – | – | – | – | eed7a4b4 |
| AF-11G35 | airFiber X 11G35 Antenna | airfiber | – | – | – | – | e9d2b791 |
| AF-24 | airFiber 24 | airfiber | – | – | – | – | 77eded28 |
| AF-24HD | airFiber 24HD | airfiber | – | – | – | – | 97dcc1fd |
| AF-2X | airFiber 2X | airfiber | – | – | – | – | 0918a2ed |
| AF-4X | airFiber 4X | airfiber | – | – | – | – | b93ab46c |
| AF-5 | airFiber 5 | airfiber | – | – | – | – | 67661428 |
| AF-5U | airFiber 5U | airfiber | – | – | – | – | 872f9258 |
| AF-5XHD | airFiber 5XHD | ltu | – | – | 0xae03 | – | 79105e2d |
| AF-LTU | airFiber LTU | ltu | – | – | 0xae04 | – | 2bc152b4 |
| AF-NxN | airFiber NxN | airfiber | – | – | – | – | 9d9dad1d |
| AF-X | airFiber X Antenna | airfiber | – | – | – | – | efc1b141 |
| AF3X | airFiber 3X | airfiber | – | – | – | – | 3e326fae |
| AF60 | airFiber 60 | airfiber | – | – | 0xdc9b | – | 86a11acd |
| AF60-HD | airFiber 60 HD | airfiber | – | – | 0xdd13 0xac12 | – | 558ee02b |
| AF60-LR | airFiber 60 Long-Range | airfiber | – | – | 0xdc9e | – | 692027fa |
| AF60-XG | airFiber 60 XG | airfiber | – | – | 0xdd11 0xac13 | – | 44a989d3 |
| AF60-XR | airFiber 60 Xtreme-Range | airfiber | – | – | 0xac11 | – | b87654ea |
| AFi-T | AmpliFi Teleport | amplifi | – | – | 0xea25 | – | 759a9527 |
| B-DB-AC | Bullet AC | airmax | – | – | 0xe2c5 | – | 304fe953 |
| B2T | Bullet M2 Titanium | airmax | – | – | 0xe2d2 | – | 067752ff |
| B5N | Bullet M5 HP | airmax | – | – | 0xe205 | – | a923c19d |
| B5T | Bullet M5 Titanium | airmax | – | – | 0xe2d5 | – | 49429ddc |
| BS5-HP | Bullet M5 HP | airmax | – | – | 0xc2a5 | – | 7820deea |
| BulletAC-IP67 | Bullet AC-IP67 | airmax | – | – | 0xe2c7 | – | bc9da25b |
| BulletM2-HP | Bullet M2 HP | airmax | – | – | 0xe2c3 0xe2c4 0xe202 | – | e74aee3a |
| GBE | GigaBEAM | airmax | – | – | 0xdc9a 0xdc75 | – | 75990a49 |
| GBE-LR | GigaBEAM LR | airmax | – | – | 0xdc99 0xdc85 | – | 44f9f19f |
| GBE-Plus | GigaBeam Plus | airmax | – | – | – | – | fb32e012 |
| LBE-5AC | LiteBeam 5AC | airmax | – | – | 0xe7f9 | – | 08e81ebb |
| LBE-5AC-23 | LiteBeam 5AC 23 | airmax | – | – | 0xe8f5 | – | ff79a38f |
| LBE-5AC-LR | LiteBeam 5AC LR | airmax | – | – | 0xe7fe | – | 74f2110b |
| LBE-5AC-XR | LiteBeam AC XR | airmax | – | – | 0xe7ff | – | 51ab738f |
| LBE-AX | LiteBeam AX | airmax | – | – | 0xa669 0xa659 | – | 246a82e4 |
| LBE-M5-23 | LiteBeam M5 | airmax | – | – | 0xe865 | – | 10fe8ecc |
| Loco5AC-5 | NanoStation 5AC loco | airmax | – | – | 0xe7fa | – | cef0ce7f |
| LocoM2 | NanoStation loco M2 | airmax | – | – | 0xe0a2 0xe867 | – | 0a34d79d |
| LocoM5 | NanoStation loco M5 | airmax | – | – | 0xe0a5 0xe8a5 0xe845 | – | aa529bfc |
| LTU-Instant | LTU Instant | ltu | – | – | 0xae10 | – | 88bce545 |
| LTU-Lite | LTU Lite | ltu | – | – | 0xae08 | – | a409544e |
| LTU-LR | LTU LR | ltu | – | – | 0xae0b | – | cf9131c3 |
| LTU-PRO | LTU Pro | ltu | – | – | 0xae06 | – | e36f93fb |
| LTU-Rocket | LTU Rocket | ltu | – | – | 0xae05 | – | a949413c |
| LTU-XR | LTU XR | ltu | – | – | 0xae11 | – | fe8bea5c |
| M2S | mPort Serial | mfi | – | – | 0xe632 | – | 11c957e1 |
| N5N | NanoStation M5 | airmax | – | – | 0xe005 0xe805 | – | bad5bf34 |
| N9N | NanoStation loco M900 | airmax | – | – | 0xe009 | – | ab0fa73a |
| NS-5AC | NanoStation 5AC | airmax | – | – | 0xe7fb | – | f13c6260 |
| NS3 | NanoStation M3 | airmax | – | – | 0xc003 | – | b757bcc1 |
| NSM2 | NanoStation M2 | airmax | – | – | 0xe012 0xe002 | – | d26632d7 |
| NSM365 | NanoStation M365 | airmax | – | – | 0xe003 | – | 92942900 |
| PS-5AC | PrismStation 5AC | airmax | – | – | 0xdc35 | – | 57d9f376 |
| R2AC-PRISM | Rocket 2AC Prism | airmax | – | – | 0xe2f3 | – | 571c4a50 |
| R2T | Rocket M2 Titanium | airmax | – | – | 0xe1d2 | – | 7c7077f2 |
| R36 | Rocket M365 | airmax | – | – | 0xe1b3 | – | 67c7e81b |
| R36-GPS | Rocket M365 | airmax | – | – | 0xe1d3 | – | 556f2061 |
| R5AC-LITE | Rocket 5AC Lite | airmax | – | – | 0xe1f5 | – | 57b1604e |
| R5AC-PRISM-M | Rocket 5AC Prism | airmax | – | – | – | – | bb5a9bbd |
| R5AC-PTMP | Rocket 5AC PTMP | airmax | – | – | – | – | 3d81332f |
| R5AC-PTP | Rocket 5AC PTP | airmax | – | – | – | – | f1950622 |
| R5N-GPS | Rocket M5 | airmax | – | – | 0xe1c5 | – | 549e7099 |
| R5T-GPS | Rocket M5 Titanium | airmax | – | – | 0xe1d5 0xe4d5 | – | 07e915e6 |
| R6N | Rocket M6 | airmax | – | – | 0xe1b6 | – | 434dbb23 |
| R9N | Rocket M900 | airmax | – | – | 0xe1b9 | – | 97817ea9 |
| R9N-GPS | Rocket M900 | airmax | – | – | 0xe1d9 | – | d6068425 |
| RM2-Ti | airMAX Rocket M2 Titanium | airmax | – | – | – | – | 74a97d06 |
| RM3 | Rocket M3 | airmax | – | – | 0xe1c3 | – | e1687d04 |
| RM3-GPS | Rocket M3 | airmax | – | – | 0xe1e3 | – | 58df3750 |
| RocketM2 | Rocket M2 | airmax | – | – | 0xe1b2 0xe112 0xe102 0xe1c2 | – | 6b6681be |
| ROCKETM5 | Rocket M5 | airmax | – | – | 0xe105 0xe1b5 0xe8b5 0xe6b5 | – | bf41f5c7 |
| RP-5AC | Rocket Prism 5AC | airmax | – | – | 0xe7e7 0xe7e9 | – | 8b4197a5 |
| U-AirWire | AirWire | unifi-network | uacc | UAPEA07 | 0xea07 | UAPEA07 | f5fb6c74 |

### Router (32)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AFi-ALN-R | AmpliFi Alien Router | amplifi | – | – | 0xda11 | – | 7534e8c9 |
| AFi-INS-R | AmpliFi Instant Router | amplifi | – | – | 0xe8f9 | – | 05d32f64 |
| AFi-R | AmpliFi HD Router | amplifi | – | – | 0xea33 | – | 2e61a336 |
| AFi-R-BK | AmpliFi HD Router | amplifi | – | – | 0xea37 | – | d1f38eb4 |
| AFi-R-G | AmpliFi HD Router | amplifi | – | – | 0xea38 | – | b07d19d7 |
| AFi-R-HD | AmpliFi HD Router | amplifi | – | – | 0xea36 | – | ffd0bf17 |
| AFi-R-LR | AmpliFi HD Router | amplifi | – | – | 0xea35 | – | 365ff112 |
| EP-R6 | EdgePoint R6 | edgemax | – | – | 0xee43 | – | c23aff77 |
| EP-R8 | EdgePoint R8 | edgemax | – | – | 0xee13 | – | 118938f6 |
| ER-10-XG | EdgeMAX EdgeRouter 10X | edgemax | – | – | – | – | e9096646 |
| ER-10X | EdgeRouter 10X | edgemax | – | – | 0xee46 | – | 4cacb80d |
| ER-12 | EdgeRouter 12 | edgemax | – | – | 0xee62 | – | caf4a671 |
| ER-12P | EdgeRouter 12P | edgemax | – | – | 0xee63 | – | cf609af5 |
| ER-4 | EdgeRouter 4 | edgemax | – | – | 0xee60 | – | 6647fbed |
| ER-6P | EdgeRouter 6P | edgemax | – | – | 0xee61 | – | 91f62eaa |
| ER-8 | EdgeRouter 8 | edgemax | – | – | 0xee12 | – | 30682ab6 |
| ER-8-XG | EdgeRouter Infinity | edgemax | – | – | 0xee51 | – | 257026a2 |
| ER-X | EdgeRouter X | edgemax | – | – | 0xee41 | – | 61ebaede |
| ER-X-SFP | EdgeRouter X SFP | edgemax | – | – | 0xee42 | – | d5921431 |
| ERLite-3 | EdgeRouter Lite | edgemax | – | – | 0xee01 | – | fce5dd1f |
| ERPoe-5 | EdgeRouter 5 PoE | edgemax | – | – | 0xee02 | – | e5745c6b |
| ERPro-8 | EdgeRouter 8 Pro | edgemax | – | – | 0xee11 | – | 82b28a62 |
| U5G-Max | U5G Max | unifi-network | umbb | UMBBE630 | 0xe630 | UMBBE630 | 77ce1d39 |
| U5G-Max-Outdoor | U5G Max Outdoor | unifi-network | umbb | UMBBE631 | 0xe631 | UMBBE631 | 2c51d3ae |
| UISP-R | UISP Router | uisp | – | – | 0xee6e | – | 5f55f54a |
| UISP-R-Lite | UISP Router Lite | uisp | – | – | 0xee6b | – | 8dafa46d |
| UISP-R-Pro | UISP Router Pro | uisp | – | – | 0xee6d | – | 038d0b30 |
| UMR | Mobile Router | unifi-mobility | – | – | 0x39f0 | – | 84aa8e5f |
| UMR-Industrial | Mobile Router Industrial | unifi-mobility | – | – | 0x7a1f | – | 6b8c6ef1 |
| UMR-Ultra | Mobile Router Ultra | unifi-mobility | – | – | 0x43c6 | – | dca80153 |
| UTR | Travel Router | unifi-network | utr | UTREA06 | 0xea06 | – | 56a6f000 |
| UTR-LR | Travel Router Long-Range | unifi-network | utr | UTREA08 | 0xea08 | – | 2af3140b |

### Sensor (18)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ULS | Motion Sensor | unifi-led | – | – | 0xec50 | – | b93e923b |
| UP-AirQuality | Protect Air Quality | unifi-protect | – | – | 0xaea6 | – | f9c0fe01 |
| UP-AlarmHub-Kit | Protect AlarmHub Kit | unifi-protect | – | – | 0xaea5 | – | bc81e5aa |
| UP-Sense | Protect Sensor | unifi-protect | – | – | 0xa912 | – | 67a5915a |
| USL-Entry-EU | SuperLink Entry Sensor | unifi-protect | – | – | 0xae95 | – | ff2578ff |
| USL-Entry-R-EU | SuperLink Entry Recessed | unifi-protect | – | – | 0xaeb2 | – | 4b9b7df7 |
| USL-Entry-R-US | SuperLink Entry Recessed | unifi-protect | – | – | 0xaeb1 | – | e04c32ee |
| USL-Entry-US | SuperLink Entry Sensor | unifi-protect | – | – | 0xae94 | – | 8ca50236 |
| USL-Environmental-EU | SuperLink Environmental Sensor | unifi-protect | – | – | 0xae93 | – | f11f9842 |
| USL-Environmental-US | SuperLink Environmental Sensor | unifi-protect | – | – | 0xae92 | – | 4521bf62 |
| USL-FOB-EU | SuperLink FOB | unifi-protect | – | – | 0xaea2 | – | be1b5d7d |
| USL-FOB-US | SuperLink FOB | unifi-protect | – | – | 0xaea1 | – | 4a3b2962 |
| USL-GlassBreak-EU | SuperLink GlassBreak Sensor | unifi-protect | – | – | 0xaea9 | – | 5e96c47c |
| USL-GlassBreak-US | SuperLink GlassBreak Sensor | unifi-protect | – | – | 0xaea8 | – | 51dc1e7c |
| USL-Motion-EU | SuperLink Motion Sensor | unifi-protect | – | – | 0xaea4 | – | 831cf51e |
| USL-Motion-US | SuperLink Motion Sensor | unifi-protect | – | – | 0xaea3 | – | b4303556 |
| USL-Smoke-EU | SuperLink Smoke Sensor | unifi-protect | – | – | 0xae97 | – | e024c436 |
| USL-Smoke-US | SuperLink Smoke Sensor | unifi-protect | – | – | 0xae96 | – | 29257ced |

### Switch (29)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| EP-S16 | EdgePoint S16 | edgemax | – | – | 0xeea9 | – | 1c5a6632 |
| ES-10X | EdgeSwitch 10X | edgemax | – | – | 0xeeb6 | – | 8c912983 |
| ES-10XP | EdgeSwitch 10XP | edgemax | – | – | 0xeeb5 | – | 23ba6ab9 |
| ES-12F | EdgeSwitch 12 Fiber | edgemax | – | – | 0xeea8 | – | bc73c67b |
| ES-16-150W | EdgeSwitch 16 150W | edgemax | – | – | 0xeea7 | – | be7414cf |
| ES-16-XG | EdgeSwitch 16 XG | edgemax | – | – | 0xeeaa | – | f6b50893 |
| ES-16XP | EdgeSwitch 16XP | edgemax | – | – | – | – | 5bd3cde2 |
| ES-18X | EdgeSwitch 18X | edgemax | – | – | 0xeeb7 | – | d4b10102 |
| ES-24-250W | EdgeSwitch 24 250W | edgemax | – | – | 0xeea3 | – | e2d70284 |
| ES-24-500W | EdgeSwitch 24 500W | edgemax | – | – | 0xeea1 | – | 55569c73 |
| ES-24-Lite | EdgeSwitch 24 Lite | edgemax | – | – | 0xeea5 0xeeb3 | – | 8e936dd2 |
| ES-48-500W | EdgeSwitch 48 500W | edgemax | – | – | 0xeea4 | – | f3816eb2 |
| ES-48-750W | EdgeSwitch 48 750W | edgemax | – | – | 0xeea2 | – | 6a2bd96c |
| ES-48-Lite | EdgeSwitch 48 Lite | edgemax | – | – | 0xeea6 0xeeb1 | – | 9d2b43d8 |
| ES-5XP | EdgeSwitch 5XP | edgemax | – | – | 0xe700 | – | d3c602aa |
| ES-8-150W | EdgeSwitch 8 150W | edgemax | – | – | 0xeeab | – | 56de3a75 |
| mFI-LD | Dimmer Switch | mfi | – | – | – | – | 43a6ef2d |
| mFI-LD-BK | Dimmer Switch Black | mfi | – | – | – | – | d2685d29 |
| N-SW | NanoSwitch | unifi-network | – | – | – | – | 61a3a78f |
| TS-16-CARRIER | ToughSwitch 16 | edgemax | – | – | – | – | a6f6e6bb |
| TSW-8 | EdgeSwitch 8XP | edgemax | – | – | 0xe701 | – | 7ea4aeb5 |
| TSW-8-POE | EdgeSwitch 8XP | edgemax | – | – | 0xe702 | – | 3885f3e0 |
| TSW-PoE-PRO | EdgeSwitch 8XP | edgemax | – | – | – | – | a53836df |
| U6-S24 | U6 Switch 24 | unifi-network | – | – | – | – | 0c888b0c |
| UDB-Switch | Device Bridge Switch | unifi-network | udb | UDBA69F | 0xa69f | UDBA69F | fd73cc37 |
| UISP-S | UISP Switch | uisp | – | – | 0xee6f | – | 2b48b51c |
| UISP-S-Pro | UISP Switch Pro | uisp | – | – | 0xeed1 | – | ccda41c6 |
| UNMS-S-Lite | UNMS Switch Lite | unifi-network | – | – | – | – | 40993424 |
| US-16 | Switch 16 | unifi-network | – | – | – | – | e377dbcb |

### Test (1)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UNKNOWN | Unknown Device | unknown | – | – | – | – | 4a1e2102 |

### Tool (13)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CRM-P | CRM Point | airmax | – | – | 0xe931 | – | af058299 |
| ETH-SP-G2 | Ethernet Surge Protector | airmax | – | – | – | – | d6f47320 |
| U-Installer | airMAX Ubiquiti Installer | airmax | – | – | – | – | f2b5f7be |
| UA-Card | Access Card | unifi-access | – | – | 0xec38 | – | 3382527b |
| UA-Pocket | Pocket Keyfob | unifi-access | – | – | – | – | 8c9f5e52 |
| UACC-SFP-Wizard | SFP Wizard | unifi-network | usfp | USFPW | 0xda27 | – | 893ab2e1 |
| UF-AE | Fiber Active Ethernet | ufiber | – | – | – | – | 95c28dca |
| UF-Instant | Fiber Instant | ufiber | – | – | 0xeec6 | – | f3c6ded6 |
| UF-OLT | Fiber OLT | ufiber | – | – | 0xeeaf 0xeeae | – | c98102b2 |
| UF-OLT-4 | Fiber OLT 4 | ufiber | – | – | 0xeec0 | – | 84447095 |
| UP-AI-Port | AI Port | unifi-protect | – | – | – | – | 132de1c1 |
| UT-ATA | Talk Telephone Adapter | unifi-talk | – | – | – | – | e503bb73 |
| WM-W | WiFiman Wizard | wifiman | – | – | – | – | a3cd30e9 |

### Viewer (9)

| SKU | Name | Line | Family | Model | System IDs | Codes | UIDB |
| --- | --- | --- | --- | --- | --- | --- | --- |
| UC-Display | Connect Display | unifi-connect | – | – | – | – | 034ab454 |
| UC-Display-SE-13 | Connect Display 13 | unifi-connect | – | – | – | – | c4fc6d32 |
| UC-Display-SE-27 | Connect Display Max | unifi-connect | – | – | – | – | 047c334e |
| UC-Display-SE-7 | Connect Display 7 | unifi-connect | – | – | – | – | 907b8ae0 |
| UC-Display13 | Connect Display 13 | unifi-connect | – | – | – | – | dac38861 |
| UC-Display21 | Connect Display 21 | unifi-connect | – | – | – | – | 2382a141 |
| UC-Display27 | Connect Display 27 | unifi-connect | – | – | – | – | 6de2bfba |
| UC-Display7 | Connect Display 7 | unifi-connect | – | – | – | – | da5b35a8 |
| UFP-VIEWPORT | Protect Viewport | unifi-protect | – | – | 0xe980 | – | 19ccb734 |

## Additional controller codes

These compiled codes have no matching UIDB system ID. An alias or display name alone cannot establish a hardware mapping.

| Code | Family | System ID | Chipset | Ports | Firmware label |
| --- | --- | --- | --- | --- | --- |
| U2M | uap | 0xe522 | ATHEROS | 1 | – |
| U7ENT | uap | 0xa681 | QCA_MIAMI | 1 | U7-Enterprise |
| UACC4D19 | uacc | 0x4d19 | ESPRESSIF | 0 | – |
| UACC4D1A | uacc | 0x4d1a | ESPRESSIF | 0 | – |
| UACCMPOEAT | uacc | 0xdcb5 | QCA_MAPLE | 1 | UACCMPOEAT |
| UAPA6BF | uap | 0xa6bf | QCA_MIAMI | 1 | – |
| UAPO6MP | uap | 0xa675 | QCA_MAPLE | 1 | U6-Pro-Outdoor |
| UCMSH | uap | 0xe570 | AKRONITE | 1 | UniFi AP-MeshXG |
| UDBA6B2 | udb | 0xa6b2 | QCA_MAPLE | 1 | – |
| UDBAC21 | udb | 0xac21 | ACORN | 1 | – |
| UDMA6B4 | udm | 0xa6b4 | ARM | 2 | – |
| UDMA6B7 | udm | 0xa6b7 | ARM | 3 | – |
| UDMEA39 | udm | 0xea39 | ARM | 12 | – |
| UDMEA4D | udm | 0xea4d | ARM | 15 | – |
| UDMSE | udm | 0xea13 | ARM | 8 | UniFi Dream Machine SE |
| UDWPRO | udm | 0xea2b | ARM | 23 | UniFi Dream Wall PRO |
| UPB | uble | 0xee76 | SILABS | 0 | Unifi Smart Power Battery |
| USPDA29 | usp | 0xda29 | ESPRESSIF | 0 | – |
| USPDA31 | usp | 0xda31 | ESPRESSIF | 0 | – |
| USWF008 | usw | 0xf008 | MARVELL | 15 | – |
| USWF064 | usw | 0xf064 | FALCON | 56 | – |
| USWF068 | usw | 0xf068 | MARVELL | 26 | – |
| USWF070 | usw | 0xf070 | MARVELL | 52 | – |

## Additional firmware labels

These firmware keys have no compiled code after case normalization. All 161 bundle records are in the JSON. Never select firmware by a marketing name alone.

| Key | Label | Base model |
| --- | --- | --- |
| G7LR | U7-LR | G7LR |
| UAP6 | U6-LR | UAP6 |
| UCK | UniFi Cloud Key | UCK |
| UCKENT | UniFi Cloud Key Enterprise | UCKENT |
| UCKG2 | UniFi Cloud Key Gen2 | UCKG2 |
| UCKP | UniFi Cloud Key Plus | UCKP |
| UXGPROV2 | Gateway Pro | UXGPROV2 |
| UXP | UniFi Express MeshPoint | UXP |
