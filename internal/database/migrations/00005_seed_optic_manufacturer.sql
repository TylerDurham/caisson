-- +goose Up
INSERT INTO manufacturer (name, category, slug, website_url) VALUES
    ('Aimpoint',                  '{optic}', 'aimpoint',                  'https://aimpoint.us'),
    ('Arken Optics',              '{optic}', 'arken',                     'https://arkenoptics.com'),
    ('ATN',                       '{optic}', 'atn',                       'https://www.atncorp.com'),
    ('Athlon Optics',             '{optic}', 'athlon',                    'https://athlonoptics.com'),
    ('Burris',                    '{optic}', 'burris',                    'https://www.burrisoptics.com'),
    ('Bushnell',                  '{optic}', 'bushnell',                  'https://www.bushnell.com'),
    ('Crimson Trace',             '{optic}', 'crimson-trace',             'https://www.crimsontrace.com'),
    ('EOTech',                    '{optic}', 'eotech',                    'https://www.eotechinc.com'),
    ('Holosun',                   '{optic}', 'holosun',                   'https://holosun.com'),
    ('Kahles',                    '{optic}', 'kahles',                    'https://www.kahles.at'),
    ('Leica',                     '{optic}', 'leica',                     'https://leica-camera.com'),
    ('Leupold',                   '{optic}', 'leupold',                   'https://www.leupold.com'),
    ('Maven',                     '{optic}', 'maven',                     'https://mavenbuilt.com'),
    ('Meopta',                    '{optic}', 'meopta',                    'https://www.meopta.com'),
    ('Nightforce',                '{optic}', 'nightforce',                'https://www.nightforceoptics.com'),
    ('Primary Arms',              '{optic}', 'primary-arms',              'https://www.primaryarms.com'),
    ('Pulsar',                    '{optic}', 'pulsar',                    'https://www.pulsar-vision.com'),
    ('Riton Optics',              '{optic}', 'riton',                     'https://ritonoptics.com'),
    ('Schmidt & Bender',          '{optic}', 'schmidt-bender',            'https://www.schmidt-bender.de'),
    ('Steiner',                   '{optic}', 'steiner',                   'https://www.steiner-optics.com'),
    ('Swampfox Optics',           '{optic}', 'swampfox',                  'https://swampfoxoptics.com'),
    ('Swarovski Optik',           '{optic}', 'swarovski-optik',           'https://www.swarovskioptik.com'),
    ('Tract Optics',              '{optic}', 'tract',                     'https://tractoptics.com'),
    ('Trijicon',                  '{optic}', 'trijicon',                  'https://www.trijicon.com'),
    ('US Optics',                 '{optic}', 'us-optics',                 'https://www.usoptics.com'),
    ('Vortex',                    '{optic}', 'vortex',                    'https://vortexoptics.com'),
    ('Zeiss',                     '{optic}', 'zeiss',                     'https://www.zeiss.com'),
    ('Zero Compromise Optic',     '{optic}', 'zero-compromise-optic',     'https://zcoptic.com')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM manufacturer WHERE created_by_id = 1 AND category = '{optic}';
