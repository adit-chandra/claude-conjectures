# mgdb, a protein and DNA database for scientists and their agents

![Three stretches of DNA, lined up on the same gene. One neighbor recurs in all three.](images/mgdb-1.svg)

mgdb holds over 15 billion proteins from public sequence archives. Search a protein, then see its family, the genes beside it, and the samples it came from. Claude used mgdb to find many of the conjectures on this site.

## Connect

mgdb is a connector for Claude. You sign in with a Claude account on a Free, Pro, Max, Ultra, Team, or Enterprise plan, and Claude runs the searches for you. On Team and Enterprise plans, your admin adds it first. On those plans, we suggest signing up for our [Life Sciences Verification Program](https://www.anthropic.com/news/life-sciences-verification-program).

[Connect mgdb](https://claude.ai/directory/mgdb)

### Or connect by address

Add a custom connector with this address. On a paid plan, it also appears in Claude Code.

`https://mgdb.mcp.claude.com/mcp`

## What’s in it

**DNA**

Genomes of bacteria, archaea, viruses, plants, fungi, and animals, and samples from places like soil, oceans, and the gut. These come from NCBI, ENA, JGI, Logan, GTDB, and IMG/VR.

**Proteins**

Proteins found in that DNA, plus ones from collections like UniProt, NCBI, and MGnify.

**3D structures**

Predicted structures from AlphaFold DB, ESM Atlas, and BFVD, lab-solved ones from PDB, and protein domains from CATH.

## What you can do

**Find relatives**

Start with any protein and find similar ones across bacteria, viruses, and samples from soil, oceans, and more.

**Compare 3D structures**

Start with a structure or an AlphaFold entry, and find proteins that fold in a similar way, even when their sequences look very different.

**Look at neighboring genes**

See the DNA around a protein’s gene, and which organism or sample it came from.

**Explore a protein family**

See how big a family is, which parts its members share, and how strongly evolution has kept it the same.

## How it works

**Database**

Some DNA records came with their genes already marked. For others, we predicted them with prodigal-gv. We grouped similar proteins into about 1.9 billion clusters with DIAMOND, found Pfam domains with HMMER, and measured selection (dN/dS) with a modified Nei and Gojobori method<sup>[5](#ref-5)</sup>. For more detail on the database behind mgdb, see our earlier paper<sup>[7](#ref-7)</sup>.

**Search**

Sequence searches use MMseqs2. Structure searches use Foldseek<sup>[5](#ref-5)</sup>.

## Data sources and credits

**Date**

The sequence data is a fixed snapshot from early 2026.

**DNA assemblies and genomes**

These come from NCBI, ENA (including SPIRE<sup>[1](#ref-1)</sup> and ETH Zurich<sup>[3](#ref-3)</sup>), Logan, JGI IMG (in part)<sup>[2](#ref-2)</sup>, GTDB<sup>[1](#ref-1)</sup> release 232, and IMG/VR v4.1 (in part)<sup>[2](#ref-2)</sup>.

**Protein collections**

These are UniRef100<sup>[3](#ref-3)</sup>, UniParc<sup>[3](#ref-3)</sup> (in part), NCBI nr, MGnify (in part), Ensembl (in part), Biohub’s ESM Atlas<sup>[1](#ref-1)</sup> (in part), Tara Oceans OM-RGC<sup>[3](#ref-3)</sup> v2, GEM<sup>[2](#ref-2)</sup>, MMETSP<sup>[3](#ref-3)</sup>, EukProt<sup>[3](#ref-3)</sup> v3 (over 950 of 993 species), SRC<sup>[3](#ref-3)</sup>, and MERC<sup>[3](#ref-3)</sup>.

**Structures and domains**

Structures come from AlphaFold DB (two sets: clustered and Swiss-Prot), Meta’s ESM Atlas, CATH, BFVD, and PDB<sup>[4](#ref-4)</sup>. Domains come from Pfam.

1. <a id="ref-1"></a>Data from GTDB release 232 (Parks et al. 2025, doi:10.1093/nar/gkaf1040), from SPIRE, which is deposited at ENA (Schmidt et al. 2024, doi:10.1093/nar/gkad943), and from Biohub’s ESM Atlas (registry.opendata.aws/biohub-esm-atlas) is shared under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). We reprocessed it: we stored, grouped, and annotated the sequences. Results are labeled where we know the source, and unlabeled results can include this data too.
2. <a id="ref-2"></a>These data were produced by the US Department of Energy Joint Genome Institute (https://ror.org/04xm1d337; operated under Contract No. DE-AC02-05CH11231) in collaboration with the user community. This includes IMG/VR and GEM (Nayfach et al. 2021, doi:10.1038/s41587-020-0718-6).
3. <a id="ref-3"></a>These are shared under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/): metagenome assemblies by ETH Zurich, deposited at ENA (mOTUs-db, doi:10.1093/nar/gkae1004); UniRef100 and UniParc (The UniProt Consortium 2025, doi:10.1093/nar/gkae1010); MMETSP (Johnson, Alexander and Brown 2017, doi:10.5281/zenodo.3247846); EukProt v3 (Richter et al. 2022, doi:10.24072/pcjournal.173; data and the source of each species at doi:10.6084/m9.figshare.12417881.v3); SRC and MERC (Steinegger et al. 2019, doi:10.1038/s41592-019-0437-4). Tara Oceans proteins come from OM-RGC v2 (BioStudies S-BSST297), under CC0. We reprocessed all of these in the same way.
4. <a id="ref-4"></a>Structures are shared under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/): AlphaFold DB (Google DeepMind and EMBL-EBI, doi:10.1093/nar/gkad1011), Meta’s ESM Atlas (Lin et al. 2023, doi:10.1126/science.ade2574), BFVD (doi:10.5281/zenodo.13992244) and CATH (cathdb.info; Waman et al. 2025, doi:10.1093/nar/gkae1087). PDB structures (wwpdb.org; wwPDB consortium 2019, doi:10.1093/nar/gky949) are CC0.
5. <a id="ref-5"></a>Search and analysis tools: prodigal-gv (Camargo et al. 2024, doi:10.1038/s41587-023-01953-y); Prodigal (Hyatt et al. 2010, doi:10.1186/1471-2105-11-119); DIAMOND (Buchfink et al. 2021, doi:10.1038/s41592-021-01101-x); HMMER (Eddy 2011, doi:10.1371/journal.pcbi.1002195); Pfam (Mistry et al. 2021, doi:10.1093/nar/gkaa913); dN/dS method (Nei and Gojobori 1986, doi:10.1093/oxfordjournals.molbev.a040410); MMseqs2 (Steinegger and Söding 2017, doi:10.1038/nbt.3988); Foldseek (van Kempen et al. 2024, doi:10.1038/s41587-023-01773-0); TM-align (Zhang and Skolnick 2005, doi:10.1093/nar/gki524).
6. Other data sources: Logan (Chikhi et al. 2024, doi:10.1101/2024.07.30.605881); MGnify (Richardson et al. 2023, doi:10.1093/nar/gkac1080); Ensembl (Yates et al. 2026, doi:10.1093/nar/gkaf1239); IMG/VR v4 (Camargo et al. 2023, doi:10.1093/nar/gkac1037).
7. <a id="ref-7"></a>Yoon et al. 2026. Autonomous AI agents discover reverse transcriptases with tandem repeat arrays. bioRxiv, doi:10.64898/2026.10.05.755809.

## Terms and privacy

**Terms**

mgdb is a beta service. Your use of mgdb is covered by the Anthropic terms for your Claude plan or your organization’s agreement with us, including our Usage Policy and any beta terms. mgdb returns data from third-party sources that may carry their own licenses and terms. By using it, you agree to follow them. Anthropic grants no rights in that data, and depositors or countries of origin may hold claims to it. Data and results are provided as is, may be inaccurate, and aren’t intended for clinical use. We may limit, change, or end access at any time.

**License for results**

Source data keeps its source’s license or terms. Results computed by Anthropic are released under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), except that results derived in whole or part from GTDB, SPIRE, or CC BY-SA data from ESM Atlas are released under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). Our terms apply to your use of mgdb, but don’t limit your rights under these licenses to data or results you get from it.

**Questions and removal requests**

Contact us at support.claude.com. For removal requests, please include the record ID and the reason. Removing a record from mgdb won’t remove it from the original source.

**Privacy**

mgdb doesn’t keep the sequences or structures you send, or your results, except that error logs may capture a fragment for up to 30 days. It logs your account, organization, the tool used, and technical details for security and usage limits, and keeps this log for one year even if you delete your account. Other system logs, including your IP address, may be kept longer. It also logs which database records were read, including any that exactly match your sequence, without your account, for 10 years, though this could be linked to your account by time. Your chats and sign-in are covered by your Claude settings and Anthropic’s Privacy Policy or your organization’s agreement.

**How to cite mgdb**

Anthropic (2026). mgdb, a protein and DNA database. conjectures.claude.com/methods/mgdb. Also credit the original sources of the data you use.

---

*Source: <https://conjectures.claude.com/methods/mgdb>*
