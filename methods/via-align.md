# VIA-align, a fast structure aligner that finds shared domains in distant proteins

![Two long protein chains that share one domain, and the two copies of that domain superposed.](images/via-align-1.svg)

VIA-align finds and aligns similar protein structures<sup>[1](#ref-1)</sup>. We used it to compare 2.27 million structures, nearly all predicted<sup>[2](#ref-2)</sup>, with one another. Claude used the matches to find new leads and to check leads from other searches.

## Get it

VIA-align is a command-line tool for Linux on x86-64 or ARM64. Version 0.3.1 is under the Apache 2.0 license. The README has the steps to install it and explains the scores.

[Get the code](https://github.com/anthropics/via-align)

### Run it

Give it two PDB or mmCIF files, a file and a folder, or a folder alone.

`via-align query.pdb folder/`

## How it works

**Search**

A small neural network turns each residue and its surroundings into a short code. Chains with matching codes in the same order are aligned, superposed, and given a search score. Only pairs that score well enough go on, fewer than 1% of all pairs among 2.27 million structures.

**Align**

VIA-align measures the distances between C-alpha atoms within each chain, then matches residues so that those distances agree in both chains. Nearby residues count most, as in DALI’s score<sup>[3](#ref-3)</sup>.

**Rank**

Hits are listed by the sum of two scores. The search score estimates how likely two chains are to be related, and rises when their relatives in the same search match too. The Z-score rates the alignment of the best-matching pair of domains: how far its score beats the one expected for domains of that size<sup>[3](#ref-3)</sup>.

## How well it does

**Accuracy**

On two test sets at 1% false positives, its aligner found 41.5% of shared domains in hard pairs from ECOD (DALI, 36.1%) and 83.8% in easier pairs from Pfam (DALI, 76.6%)<sup>[4](#ref-4)</sup>. On the 248 hard pairs not seen in development, it performed comparably to DALI<sup>[1](#ref-1)</sup>.

**Speed**

In one run, VIA-align took about 380 times less CPU time per pair than DALI, or 84 times less when file preparation is included<sup>[1](#ref-1)</sup>.

## Limits

**False and missing hits**

Simple shapes, especially helices, can look alike even when proteins aren’t related. The search also skips most weak matches, so two proteins may still be related even if VIA-align doesn’t find a match.

**Scope**

VIA-align compares one protein chain with another, not whole complexes. It only finds matches where the shared parts come in the same order in both chains.

**The code**

We’re sharing this code as is, alongside our research. We don’t plan to maintain it or accept contributions. If you’re using files from a source you don’t trust, run VIA-align in a sandbox.

## Citing and credits

1. <a id="ref-1"></a>The methods paper of Claude Conjectures (2026), https://www.anthropic.com/document/scaling-agentic-discovery-reveals-anomalous-biological-phenomena. To cite the code, give its version (0.3.1) and address, https://github.com/anthropics/via-align. Full credits are in METHODS.md and NOTICE in the repository.
2. <a id="ref-2"></a>AlphaFold Data Copyright (2022) DeepMind Technologies Limited, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), alphafold.ebi.ac.uk (Jumper et al. 2021, doi:10.1038/s41586-021-03819-2; Varadi et al. 2024, doi:10.1093/nar/gkad1011). Clusters from Barrio-Hernandez et al. 2023, doi:10.1038/s41586-023-06510-w.
3. <a id="ref-3"></a>DALI: score (Holm and Sander 1993, doi:10.1006/jmbi.1993.1489); domains (Holm and Sander 1994, doi:10.1002/prot.340190309); Z-score (Holm 2020, doi:10.1002/pro.3749); DaliLite v5, used in the tests (Holm 2019, doi:10.1093/bioinformatics/btz536).
4. <a id="ref-4"></a>Test pairs: ECOD (Cheng et al. 2014, doi:10.1371/journal.pcbi.1003926); Pfam 39.0 (Paysan-Lafosse et al. 2025, doi:10.1093/nar/gkae997).

---

*Source: <https://conjectures.claude.com/methods/via-align>*
