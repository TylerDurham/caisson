INSERT INTO manufacturer (name, legal_name, slug, product_categories, country_code, region, city, founded_year, website_url)
VALUES
    ('Leupold',  'Leupold & Stevens, Inc.', 'leupold',  '{optic,mount}',                 'US', 'OR', 'Beaverton',   1907, 'https://www.leupold.com'),
    ('Federal',  'Federal Cartridge Company', 'federal', '{ammunition}',                  'US', 'MN', 'Anoka',       1922, 'https://www.federalpremium.com'),
    ('Sig Sauer','Sig Sauer, Inc.',          'sig-sauer','{firearm,ammunition,optic,suppressor}', 'US', 'NH', 'Newington', 1985, 'https://www.sigsauer.com'),
    ('Magpul',   'Magpul Industries Corp.',  'magpul',   '{magazine,stock_chassis,accessory}', 'US', 'TX', 'Austin',   1999, 'https://magpul.com');

-- Firearm manufacturers. region is a US state code, or a region name elsewhere.
-- founded_year is the year the company or brand began, not the current legal entity.
INSERT INTO manufacturer (name, legal_name, slug, product_categories, country_code, region, city, founded_year, website_url)
VALUES
    ('Glock',                'GLOCK Ges.m.b.H.',                       'glock',                '{firearm}', 'AT', 'Lower Austria',      'Deutsch-Wagram',      1963, 'https://www.glock.com'),
    ('Smith & Wesson',       'Smith & Wesson Inc.',                    'smith-wesson',         '{firearm}', 'US', 'TN',                 'Maryville',           1852, 'https://www.smith-wesson.com'),
    ('CZ',                   'Česká zbrojovka a.s.',                   'cz',                   '{firearm}', 'CZ', 'Zlín',               'Uherský Brod',        1936, 'https://www.czub.cz'),
    ('Ruger',                'Sturm, Ruger & Co., Inc.',               'ruger',                '{firearm}', 'US', 'CT',                 'Southport',           1949, 'https://ruger.com'),
    ('Springfield Armory',   'Springfield Armory, Inc.',               'springfield-armory',   '{firearm}', 'US', 'IL',                 'Geneseo',             1974, 'https://www.springfield-armory.com'),
    ('Beretta',              'Fabbrica d''Armi Pietro Beretta S.p.A.', 'beretta',              '{firearm}', 'IT', 'Lombardy',           'Gardone Val Trompia', 1526, 'https://www.beretta.com'),
    ('Benelli',              'Benelli Armi S.p.A.',                    'benelli',              '{firearm}', 'IT', 'Marche',             'Urbino',              1967, 'https://www.benelli.it'),
    ('Heckler & Koch',       'Heckler & Koch GmbH',                    'heckler-koch',         '{firearm}', 'DE', 'Baden-Württemberg',  'Oberndorf am Neckar', 1949, 'https://www.heckler-koch.com'),
    ('Walther',              'Carl Walther GmbH',                      'walther',              '{firearm}', 'DE', 'Baden-Württemberg',  'Ulm',                 1886, 'https://www.carl-walther.com'),
    ('FN Herstal',           'FN Herstal S.A.',                        'fn-herstal',           '{firearm}', 'BE', 'Liège',              'Herstal',             1889, 'https://www.fnherstal.com'),
    ('Browning',             'Browning Arms Company',                  'browning',             '{firearm}', 'US', 'UT',                 'Morgan',              1927, 'https://www.browning.com'),
    ('Colt',                 'Colt''s Manufacturing Company LLC',      'colt',                 '{firearm}', 'US', 'CT',                 'West Hartford',       1855, 'https://www.colt.com'),
    ('Mossberg',             'O.F. Mossberg & Sons, Inc.',             'mossberg',             '{firearm}', 'US', 'CT',                 'North Haven',         1919, 'https://www.mossberg.com'),
    ('Savage Arms',          'Savage Arms, Inc.',                      'savage-arms',          '{firearm}', 'US', 'MA',                 'Westfield',           1894, 'https://savagearms.com'),
    ('Remington',            'RemArms, LLC',                           'remington',            '{firearm}', 'US', 'GA',                 'LaGrange',            1816, 'https://www.remarms.com'),
    ('Marlin',               NULL,                                     'marlin',               '{firearm}', 'US', 'NC',                 'Mayodan',             1870, 'https://www.marlinfirearms.com'),
    ('Henry Repeating Arms', 'Henry RAC Holding Corp.',                'henry-repeating-arms', '{firearm}', 'US', 'WI',                 'Rice Lake',           1996, 'https://www.henryusa.com'),
    ('Kimber',               'Kimber Mfg., Inc.',                      'kimber',               '{firearm}', 'US', 'AL',                 'Troy',                1979, 'https://www.kimberamerica.com'),
    ('Daniel Defense',       'Daniel Defense, LLC',                    'daniel-defense',       '{firearm}', 'US', 'GA',                 'Black Creek',         2000, 'https://danieldefense.com'),
    ('Taurus',               'Taurus Armas S.A.',                      'taurus',               '{firearm}', 'BR', 'Rio Grande do Sul',  'São Leopoldo',        1939, 'https://www.taurusarmas.com.br'),
    ('Sako',                 'Sako Ltd.',                              'sako',                 '{firearm}', 'FI', 'Kanta-Häme',         'Riihimäki',           1921, 'https://www.sako.global')
ON CONFLICT DO NOTHING;

-- Subsidiary brands
UPDATE manufacturer m SET parent_id = p.manufacturer_id
FROM (VALUES ('browning', 'fn-herstal'), ('marlin', 'ruger')) AS link (child, parent)
JOIN manufacturer p ON p.slug = link.parent
WHERE m.slug = link.child AND m.parent_id IS NULL;
