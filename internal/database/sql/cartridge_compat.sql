SELECT chamber.name AS chambered_in,
       round.name   AS also_fires
FROM cartridge_compat cc
JOIN cartridge chamber ON chamber.id = cc.chambered_in_id
JOIN cartridge round   ON round.id   = cc.compatible_with_id
ORDER BY chamber.name, round.name;
