-- +goose Up
-- Common centerfire and rimfire cartridges. Diameters are nominal bullet diameters.
-- Interchangeable pairs (e.g. .223 Rem / 5.56 NATO) are kept as separate rows
-- so their relationship can be described in cartridge_compat.
INSERT INTO cartridge (name, aliases, category, diameter_in, diameter_mm) VALUES
    -- Handgun
    ('.25 ACP',             ARRAY['6.35mm Browning', '6.35x16mmSR'],               'centerfire', 0.251,  6.38),
    ('.32 ACP',             ARRAY['7.65mm Browning', '7.65x17mmSR'],               'centerfire', 0.312,  7.92),
    ('.327 Federal Magnum', ARRAY['.327 Fed Mag'],                                 'centerfire', 0.312,  7.92),
    ('.380 ACP',            ARRAY['9mm Short', '9mm Kurz', '9x17mm'],              'centerfire', 0.355,  9.02),
    ('9mm Luger',           ARRAY['9x19mm', '9mm Parabellum', '9mm NATO'],         'centerfire', 0.355,  9.02),
    ('9mm Makarov',         ARRAY['9x18mm Makarov', '9x18mm PM'],                  'centerfire', 0.363,  9.22),
    ('.38 Special',         ARRAY['.38 Spl', '.38 S&W Special'],                   'centerfire', 0.357,  9.07),
    ('.38 Super',           ARRAY['.38 Super Auto', '.38 Super +P'],               'centerfire', 0.356,  9.04),
    ('.357 Magnum',         ARRAY['.357 Mag', '.357 S&W Magnum'],                  'centerfire', 0.357,  9.07),
    ('.357 SIG',            NULL,                                                  'centerfire', 0.355,  9.02),
    ('.40 S&W',             ARRAY['.40 Smith & Wesson', '10x22mm'],                'centerfire', 0.400, 10.16),
    ('10mm Auto',           ARRAY['10mm', '10x25mm'],                              'centerfire', 0.400, 10.16),
    ('.44 Special',         ARRAY['.44 Spl', '.44 S&W Special'],                   'centerfire', 0.429, 10.90),
    ('.44 Magnum',          ARRAY['.44 Mag', '.44 Remington Magnum'],              'centerfire', 0.429, 10.90),
    ('.45 ACP',             ARRAY['.45 Auto', '11.43x23mm'],                       'centerfire', 0.452, 11.48),
    ('.45 GAP',             ARRAY['.45 Glock Automatic Pistol'],                   'centerfire', 0.452, 11.48),
    ('.45 Colt',            ARRAY['.45 Long Colt', '.45 LC'],                      'centerfire', 0.452, 11.48),
    ('.454 Casull',         NULL,                                                  'centerfire', 0.452, 11.48),
    ('.460 S&W Magnum',     ARRAY['.460 S&W'],                                     'centerfire', 0.452, 11.48),
    ('.500 S&W Magnum',     ARRAY['.500 S&W'],                                     'centerfire', 0.500, 12.70),
    ('5.7x28mm',            ARRAY['5.7 FN', '5.7x28'],                             'centerfire', 0.224,  5.69),
    ('7.62x25mm Tokarev',   ARRAY['7.62 Tokarev', '7.62x25'],                      'centerfire', 0.309,  7.85),

    -- Rifle: .17 to .22
    ('.17 Hornet',          ARRAY['.17 Hornady Hornet'],                           'centerfire', 0.172,  4.37),
    ('.204 Ruger',          NULL,                                                  'centerfire', 0.204,  5.18),
    ('.22 Hornet',          NULL,                                                  'centerfire', 0.224,  5.69),
    ('.222 Remington',      ARRAY['.222 Rem', 'Triple Deuce'],                     'centerfire', 0.224,  5.69),
    ('.223 Remington',      ARRAY['.223 Rem', '.223'],                             'centerfire', 0.224,  5.69),
    ('5.56x45mm NATO',      ARRAY['5.56 NATO', '5.56x45mm', '5.56'],               'centerfire', 0.224,  5.69),
    ('.22-250 Remington',   ARRAY['.22-250', '.22-250 Rem'],                       'centerfire', 0.224,  5.69),
    ('.220 Swift',          NULL,                                                  'centerfire', 0.224,  5.69),
    ('.224 Valkyrie',       NULL,                                                  'centerfire', 0.224,  5.69),
    ('5.45x39mm',           ARRAY['5.45 Soviet', '5.45x39'],                       'centerfire', 0.221,  5.61),

    -- Rifle: 6mm to 7mm
    ('.243 Winchester',     ARRAY['.243 Win', '.243'],                             'centerfire', 0.243,  6.17),
    ('6mm ARC',             ARRAY['6mm Advanced Rifle Cartridge'],                 'centerfire', 0.243,  6.17),
    ('6mm Creedmoor',       ARRAY['6 Creedmoor', '6mm CM'],                        'centerfire', 0.243,  6.17),
    ('.25-06 Remington',    ARRAY['.25-06', '.25-06 Rem'],                         'centerfire', 0.257,  6.53),
    ('.257 Weatherby Magnum', ARRAY['.257 Wby Mag'],                               'centerfire', 0.257,  6.53),
    ('6.5 Grendel',         ARRAY['6.5x39mm'],                                     'centerfire', 0.264,  6.71),
    ('6.5 Creedmoor',       ARRAY['6.5 CM', '6.5mm Creedmoor'],                    'centerfire', 0.264,  6.71),
    ('6.5 PRC',             ARRAY['6.5 Precision Rifle Cartridge'],                'centerfire', 0.264,  6.71),
    ('6.5x55mm Swedish',    ARRAY['6.5x55 Swede', '6.5x55mm Mauser'],              'centerfire', 0.264,  6.71),
    ('.260 Remington',      ARRAY['.260 Rem', '6.5-08'],                           'centerfire', 0.264,  6.71),
    ('6.8 SPC',             ARRAY['6.8mm Remington SPC', '6.8x43mm'],              'centerfire', 0.277,  7.04),
    ('.270 Winchester',     ARRAY['.270 Win', '.270'],                             'centerfire', 0.277,  7.04),
    ('.270 WSM',            ARRAY['.270 Winchester Short Magnum'],                 'centerfire', 0.277,  7.04),
    ('7x57mm Mauser',       ARRAY['7mm Mauser', '.275 Rigby'],                     'centerfire', 0.284,  7.21),
    ('7mm-08 Remington',    ARRAY['7mm-08', '7mm-08 Rem'],                         'centerfire', 0.284,  7.21),
    ('.280 Ackley Improved', ARRAY['.280 AI'],                                     'centerfire', 0.284,  7.21),
    ('7mm Remington Magnum', ARRAY['7mm Rem Mag', '7mm Mag'],                      'centerfire', 0.284,  7.21),
    ('7mm PRC',             ARRAY['7mm Precision Rifle Cartridge'],                'centerfire', 0.284,  7.21),

    -- Rifle: .30 caliber
    ('.30 Carbine',         ARRAY['7.62x33mm', '.30 M1 Carbine'],                  'centerfire', 0.308,  7.82),
    ('.300 AAC Blackout',   ARRAY['.300 BLK', '.300 Blackout', '7.62x35mm'],       'centerfire', 0.308,  7.82),
    ('.30-30 Winchester',   ARRAY['.30-30', '.30 WCF'],                            'centerfire', 0.308,  7.82),
    ('.308 Winchester',     ARRAY['.308 Win', '.308'],                             'centerfire', 0.308,  7.82),
    ('7.62x51mm NATO',      ARRAY['7.62 NATO', '7.62x51mm'],                       'centerfire', 0.308,  7.82),
    ('.30-06 Springfield',  ARRAY['.30-06', '7.62x63mm'],                          'centerfire', 0.308,  7.82),
    ('.300 Winchester Magnum', ARRAY['.300 Win Mag', '.300 WM'],                   'centerfire', 0.308,  7.82),
    ('.300 WSM',            ARRAY['.300 Winchester Short Magnum'],                 'centerfire', 0.308,  7.82),
    ('.300 PRC',            ARRAY['.300 Precision Rifle Cartridge'],               'centerfire', 0.308,  7.82),
    ('.300 Weatherby Magnum', ARRAY['.300 Wby Mag'],                               'centerfire', 0.308,  7.82),
    ('7.62x39mm',           ARRAY['7.62 Soviet', '7.62x39'],                       'centerfire', 0.311,  7.90),
    ('7.62x54mmR',          ARRAY['7.62x54R', '7.62 Russian'],                     'centerfire', 0.311,  7.90),
    ('.303 British',        ARRAY['.303', '7.7x56mmR'],                            'centerfire', 0.311,  7.90),

    -- Rifle: 8mm and larger
    ('8mm Mauser',          ARRAY['7.92x57mm Mauser', '8x57mm IS', '8mm'],         'centerfire', 0.323,  8.20),
    ('.338 Winchester Magnum', ARRAY['.338 Win Mag'],                              'centerfire', 0.338,  8.59),
    ('.338 Lapua Magnum',   ARRAY['.338 Lapua', '8.6x70mm'],                       'centerfire', 0.338,  8.59),
    ('.350 Legend',         NULL,                                                  'centerfire', 0.355,  9.02),
    ('.35 Remington',       ARRAY['.35 Rem'],                                      'centerfire', 0.358,  9.09),
    ('.375 H&H Magnum',     ARRAY['.375 H&H', '9.5x72mm'],                         'centerfire', 0.375,  9.53),
    ('.450 Bushmaster',     NULL,                                                  'centerfire', 0.452, 11.48),
    ('.458 SOCOM',          NULL,                                                  'centerfire', 0.458, 11.63),
    ('.45-70 Government',   ARRAY['.45-70', '.45-70 Govt'],                        'centerfire', 0.458, 11.63),
    ('.50 BMG',             ARRAY['12.7x99mm NATO', '.50 Browning Machine Gun'],   'centerfire', 0.510, 12.95)
ON CONFLICT (name) DO NOTHING;

INSERT INTO cartridge (name, aliases, category, diameter_in, diameter_mm) VALUES
    ('.17 Mach 2',          ARRAY['.17 HM2', '.17 Hornady Mach 2'],                'rimfire',    0.172,  4.37),
    ('.17 HMR',             ARRAY['.17 Hornady Magnum Rimfire'],                   'rimfire',    0.172,  4.37),
    ('.17 WSM',             ARRAY['.17 Winchester Super Magnum'],                  'rimfire',    0.172,  4.37),
    ('5mm Remington Magnum', ARRAY['5mm Rem Mag', '5mm RFM'],                      'rimfire',    0.204,  5.18),
    ('.22 Short',           ARRAY['.22 S'],                                        'rimfire',    0.223,  5.66),
    ('.22 Long',            ARRAY['.22 L'],                                        'rimfire',    0.223,  5.66),
    ('.22 LR',              ARRAY['.22 Long Rifle', '.22', '5.6x15mmR'],           'rimfire',    0.223,  5.66),
    ('.22 WRF',             ARRAY['.22 Winchester Rimfire', '.22 Remington Special'], 'rimfire', 0.224,  5.69),
    ('.22 WMR',             ARRAY['.22 Magnum', '.22 Mag', '.22 Winchester Magnum Rimfire'], 'rimfire', 0.224, 5.69)
ON CONFLICT (name) DO NOTHING;

-- Shotgun. One row per gauge + shell length, since chambers are length-specific.
-- Diameter is the nominal bore diameter. .410 is a bore size, not a gauge; it is
-- stored as its traditional gauge equivalent (67) to satisfy the gauge > 0 check.
INSERT INTO cartridge (name, aliases, category, diameter_in, diameter_mm, gauge, shell_length_in) VALUES
    ('10 Gauge 3-1/2"',     ARRAY['10 ga 3.5"', '10/89'],                          'shotgun',    0.775, 19.69, 10, 3.500),
    ('12 Gauge 2-3/4"',     ARRAY['12 ga 2.75"', '12/70'],                         'shotgun',    0.729, 18.52, 12, 2.750),
    ('12 Gauge 3"',         ARRAY['12 ga 3"', '12/76'],                            'shotgun',    0.729, 18.52, 12, 3.000),
    ('12 Gauge 3-1/2"',     ARRAY['12 ga 3.5"', '12/89'],                          'shotgun',    0.729, 18.52, 12, 3.500),
    ('16 Gauge 2-3/4"',     ARRAY['16 ga 2.75"', '16/70'],                         'shotgun',    0.662, 16.81, 16, 2.750),
    ('20 Gauge 2-3/4"',     ARRAY['20 ga 2.75"', '20/70'],                         'shotgun',    0.615, 15.62, 20, 2.750),
    ('20 Gauge 3"',         ARRAY['20 ga 3"', '20/76'],                            'shotgun',    0.615, 15.62, 20, 3.000),
    ('28 Gauge 2-3/4"',     ARRAY['28 ga 2.75"', '28/70'],                         'shotgun',    0.550, 13.97, 28, 2.750),
    ('.410 Bore 2-1/2"',    ARRAY['.410 2.5"', '36/65'],                           'shotgun',    0.410, 10.41, 67, 2.500),
    ('.410 Bore 3"',        ARRAY['.410 3"', '36/76'],                             'shotgun',    0.410, 10.41, 67, 3.000)
ON CONFLICT (name) DO NOTHING;

-- +goose Down
DELETE FROM cartridge WHERE created_by_id = 1;
