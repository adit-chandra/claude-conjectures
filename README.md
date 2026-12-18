# Claude Conjectures

This unofficial mirror makes the Claude Conjectures catalog easier for AI agents and people to search, read, and cite. Each conjecture has its own Markdown file and figures, so you can explore the catalog offline after cloning the repository.

To browse by topic, open a chapter below. For programmatic access, start with [`data/index.json`](data/index.json) and follow each version’s `path` relative to [`data/`](data) to read the full JSON record.

The mirror syncs automatically. [Anthropic’s website](https://conjectures.claude.com) is the authoritative source.

## About the catalog

From [Claude Conjectures](https://conjectures.claude.com)

> Scientists at Anthropic have been working with Claude to search public scientific data for noteworthy patterns. This work has produced tens of thousands of candidate discoveries in biology. We call the most promising of these candidates “conjectures”—statements that are supported by strong evidence, but that haven’t been confirmed experimentally. We’re sharing a curated list of conjectures on this site.
>
> Experimental testing is the next important stage to determine which conjectures hold up. So we’re inviting scientists to investigate them—and providing up to $100 million in grants to support their work. If a conjecture is relevant to their field, or they’re already exploring a closely related idea, they can apply for a grant to pursue it by following the instructions on each conjecture’s page.

## Catalogs

### [Catalog I: Genome Gazing](genome-gazing/README.md)

Published December 17, 2026 · 270 conjectures

- [Chapter I: New nucleotides and genetic codes](genome-gazing/1-genetic-codes/README.md) (44)
- [Chapter II: Nature's gene editors](genome-gazing/2-gene-editors/README.md) (60)
- [Chapter III: Novelties and oddities in splicing](genome-gazing/3-splicing/README.md) (43)
- [Chapter IV: Extensions of the central dogma](genome-gazing/4-central-dogma/README.md) (3)
- [Chapter V: Genome rearrangement and chromosome biology](genome-gazing/5-genome-rearrangement/README.md) (33)
- [Chapter VI: Mobile DNA and gene transfer](genome-gazing/6-mobile-dna/README.md) (33)
- [Chapter VII: Origins of cellular complexity](genome-gazing/7-cellular-complexity/README.md) (33)
- [Chapter VIII: Animal and human biology](genome-gazing/8-animals-and-humans/README.md) (21)

## More

- [Supported findings](findings.md) (4)
- [About Claude Conjectures](about.md)
- [EXPLORATION GRANT PROGRAM TERMS](grant-terms.md)
- [Grants FAQ](grants-faq.md)
- [Methods and tools](methods/README.md)
  - [mgdb, a protein and DNA database for scientists and their agents](methods/mgdb.md)
  - [VIA-align, a fast structure aligner that finds shared domains in distant proteins](methods/via-align.md)
- [RSS feed of catalog updates](https://conjectures.claude.com/rss.xml)

## About this mirror

Every file listed above is generated from the website's published data by the tool in this repository. Do not edit those files by hand, because the next sync overwrites them.

- Each conjecture has its own folder, holding a `README.md` and its figures, inside the folder of its chapter.
- [`data/`](data) holds the unmodified source data: `index.json` lists every conjecture, and `c/<id>/v<n>/page.json` holds each published version.
- [`SYNC.md`](SYNC.md) explains how the mirror is updated and how to run a sync yourself.

The text and figures are © Anthropic PBC and are reproduced from the public website. This repository grants no additional rights to them.
