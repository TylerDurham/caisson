I'll check "firesafe" for conflicts, then look at a few other names.

"firesafe" has some real problems. Let me check a few alternatives.

I'd drop "firesafe." It has three separate problems:

- **A trademark may cover software.** Firesafe AI Inc. filed a "FireSafe" trademark in October 2025. It lists sensor systems, comprised of optical sensors, for use in the detection of wildfires; fire detectors for use in wildfire detection; computer software for monitoring, modeling. Because the filing includes software, it's the one most likely to cause trouble. They filed in Canada too, and both applications were still pending when last updated.
- **The name is already used for fire-safety software.** There's an existing Firesafe product, a fire protection inspection and maintenance platform for tracking deficiencies, scheduling inspections, and managing compliance. There's also a Norwegian Firesafe company that was founded in 1981. Searches for "firesafe" will mostly turn up fire extinguishers and sprinklers, not your project.
- **A firearm app already has a nearly identical name.** FirearmSafe is the original app for responsible firearm owners who want to safely store information about their guns, ammo, accessories and more. That's the same use as yours.

**Other names are taken too.** I checked a few obvious alternatives and they're already used by apps like yours:
- **Armorer** is the firearm maintenance tracker built for serious shooters, with a paid Pro tier.
- **Range Book** is an iOS app to record your range visits.
- **Round Count** keeps an accurate round count for every firearm you own.
- **Cannery** is close to your idea: an open-source, self-hosted app for tracking ammunition inventory and range-day usage, built on Elixir, Phoenix, and PostgreSQL.
- There's also **Pew Pew Collection**, a self-hosted firearm inventory app that runs entirely on your own hardware, and **ThinLineVault**.

Avoid names built on "vault," "armory," "arsenal," "range," or "round." They're crowded.

**Names that looked clear:**
- **caisson**: an ammunition chest or wagon, so it fits ammo storage and sounds like infrastructure. I found no firearm or self-hosted app using it. It's my top pick.
- **cartouche**: the inspector's stamp on a military rifle stock, which fits a records app. I found no firearm app conflict. It's harder to spell, though.
- **bandolier**: a pocketed belt for holding ammunition. The meaning fits, but a crossbody phone-case brand already has an app called Bandolier, so it's weaker.

All three work as short lowercase Go binary names. Before you commit to one, check that the GitHub org, the domain, and the Docker Hub/GHCR namespace are free, and search USPTO for live marks covering software. My searches weren't exhaustive, and I'm not a lawyer.
