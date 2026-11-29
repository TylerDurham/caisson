ALTER TABLE cartridge
    ADD CONSTRAINT cartridge_non_zero_gauge       CHECK (category <> 'shotgun' OR gauge > 0),
    ADD CONSTRAINT cartridge_gauge_only_shotgun   CHECK (gauge IS NULL OR category = 'shotgun'),
    ADD CONSTRAINT cartridge_shotgun_needs_length CHECK (category <> 'shotgun' OR shell_length_in IS NOT NULL);

ALTER TABLE cartridge_compat
    ADD CONSTRAINT cartridge_compat_not_self CHECK (chambered_in_id <> compatible_with_id);
