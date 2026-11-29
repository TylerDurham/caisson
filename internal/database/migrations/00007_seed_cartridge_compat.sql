-- +goose Up
-- Cartridges that can be safely fired from a chamber made for another cartridge.
-- Direction matters: chambered_in is the chamber, compatible_with is the round
-- it also accepts. The reverse is generally NOT safe (e.g. .223 chamber firing 5.56).
INSERT INTO cartridge_compat (chambered_in_id, compatible_with_id)
SELECT chamber.id, round.id
FROM (VALUES
    -- Rifle
    ('5.56x45mm NATO',       '.223 Remington'),
    ('.308 Winchester',      '7.62x51mm NATO'),

    -- Handgun
    ('.357 Magnum',          '.38 Special'),
    ('.44 Magnum',           '.44 Special'),
    ('.454 Casull',          '.45 Colt'),
    ('.460 S&W Magnum',      '.454 Casull'),
    ('.460 S&W Magnum',      '.45 Colt'),

    -- Rimfire
    ('.22 LR',               '.22 Long'),
    ('.22 LR',               '.22 Short'),
    ('.22 WMR',              '.22 WRF'),

    -- Shotgun: longer chambers accept shorter shells of the same gauge
    ('12 Gauge 3"',          '12 Gauge 2-3/4"'),
    ('12 Gauge 3-1/2"',      '12 Gauge 3"'),
    ('12 Gauge 3-1/2"',      '12 Gauge 2-3/4"'),
    ('20 Gauge 3"',          '20 Gauge 2-3/4"'),
    ('.410 Bore 3"',         '.410 Bore 2-1/2"')
) AS pair (chambered_in, compatible_with)
JOIN cartridge chamber ON chamber.name = pair.chambered_in
JOIN cartridge round   ON round.name   = pair.compatible_with
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM cartridge_compat WHERE created_by_id = 1;
