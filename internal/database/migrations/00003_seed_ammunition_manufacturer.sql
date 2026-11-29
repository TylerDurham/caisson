-- +goose Up
INSERT INTO manufacturer (name, category, slug, website_url) VALUES
    ('Aguila',                  '{ammunition}', 'aguila',                  'https://www.aguilaammo.com'),
    ('Ammo Inc',                '{ammunition}', 'ammo-inc',                'https://ammoinc.com'),
    ('Armscor',                 '{ammunition}', 'armscor',                 'https://www.armscor.com'),
    ('Barnes',                  '{ammunition}', 'barnes',                  'https://www.barnesbullets.com'),
    ('Black Hills Ammunition',  '{ammunition}', 'black-hills',             'https://www.black-hills.com'),
    ('Buffalo Bore',            '{ammunition}', 'buffalo-bore',            'https://www.buffalobore.com'),
    ('CCI',                     '{ammunition}', 'cci',                     'https://www.cci-ammunition.com'),
    ('Eley',                    '{ammunition}', 'eley',                    'https://www.eley.co.uk'),
    ('Federal',                 '{ammunition}', 'federal',                 'https://www.federalpremium.com'),
    ('Fiocchi',                 '{ammunition}', 'fiocchi',                 'https://www.fiocchiusa.com'),
    ('Hornady',                 '{ammunition}', 'hornady',                 'https://www.hornady.com'),
    ('HSM',                     '{ammunition}', 'hsm',                     'https://www.hsmammunition.com'),
    ('Lapua',                   '{ammunition}', 'lapua',                   'https://www.lapua.com'),
    ('Magtech',                 '{ammunition}', 'magtech',                 'https://www.magtechammunition.com'),
    ('Norma',                   '{ammunition}', 'norma',                   'https://www.norma-ammunition.com'),
    ('Nosler',                  '{ammunition}', 'nosler',                  'https://www.nosler.com'),
    ('PMC',                     '{ammunition}', 'pmc',                     'https://www.pmcammo.com'),
    ('Prvi Partizan',           '{ammunition}', 'prvi-partizan',           'https://www.prvipartizan.com'),
    ('Remington Ammunition',    '{ammunition}', 'remington-ammunition',    'https://www.remington.com'),
    ('RWS',                     '{ammunition}', 'rws',                     'https://www.rws-ammunition.com'),
    ('Sellier & Bellot',        '{ammunition}', 'sellier-bellot',          'https://www.sellier-bellot.cz'),
    ('Speer',                   '{ammunition}', 'speer',                   'https://www.speer.com'),
    ('Underwood',               '{ammunition}', 'underwood',               'https://www.underwoodammo.com'),
    ('Winchester',              '{ammunition}', 'winchester-ammunition',   'https://www.winchester.com'),
    ('Wolf',                    '{ammunition}', 'wolf',                    'https://www.wolfammo.com')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM manufacturer WHERE created_by_id = 1 AND category = '{ammunition}';
