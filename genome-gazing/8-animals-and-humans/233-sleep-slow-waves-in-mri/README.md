# Magnetic fields from neuronal currents may directly shift MRI phase during human sleep slow waves

[Claude Conjectures](../../../README.md) › [Catalog I: Genome Gazing](../../README.md) › [Chapter VIII: Animal and human biology](../README.md) › Conjecture XII

**Status:** Conjecture · [View on conjectures.claude.com](https://conjectures.claude.com/genome-gazing/233)

## Significance if true

Functional MRI is thought to detect neuronal activity only indirectly, through delayed changes in blood flow. However, neuronal currents also generate a weak magnetic field. If the conjecture is correct, this field would instantly shift image phase, an angle that MRI records alongside brightness, during the slow electrical waves of sleep. This faint shift would emerge when hours of scans are aligned to EEG and averaged. An ordinary MRI sequence could thus capture a direct trace of slow neuronal currents in the sleeping brain.

## Summary

The search for neuronal magnetic fields with MRI goes back decades, to experiments on current-carrying wires [[1]](#ref-1) and cultured brain tissue [[2]](#ref-2). A model suggested that spontaneous activity in humans might be detectable [[3]](#ref-3). Perhaps the best evidence yet that MRI can detect neuronal magnetic fields comes from the isolated turtle cerebellum [[4]](#ref-4). In humans, MRI studies have reported fields from delta and theta waves [[5]](#ref-5) and signal changes during epileptic spikes [[6]](#ref-6), but results for alpha waves conflict [[7]](#ref-7)[[8]](#ref-8). A spin-lock study also reported suggestive evidence (reviewed in [[4]](#ref-4)). A public dataset of simultaneous EEG and 3-tesla MRI now shows that, during non-REM sleep, the phase (angle) of the MRI signal tracks the magnetic field predicted from slow waves in frontal EEG. In ten adults, the phase shift was estimated at 0.67 times its predicted size, and a separate reanalysis of the same dataset gave a similar value (0.64) in five additional sleepers (Fig. 1a, b). As expected for a weak magnetic field, image brightness did not track the prediction, and phase tracked it best at zero delay. The neuronal currents of slow waves may thus shift MRI phase directly, through their magnetic field (Fig. 1a).

![Usual functional MRI sees neuronal activity seconds later as a brightness change caused by blood flow, whereas sleep slow waves may turn the MRI phase angle at zero delay through their magnetic field, and bars show that phase tracks the predicted field in ten adults and five more sleepers while brightness does not and that phase does not track swapped EEG, which argues against an artifact that is the same in every heartbeat or breath.](figure.svg)

**Fig. 1.** The neuronal magnetic field of frontal sleep slow waves may shift MRI phase (signal angle). (a) Functional MRI (fMRI) usually detects neuronal activity through blood flow that changes brightness seconds later, whereas this field would shift phase instantly during a wave (angle exaggerated, traces idealized). Dashes mark proposals or predictions. (b) Bars show regression slopes on the EEG-predicted field, where 1 indicates the predicted shift. The phase slope is 0.67 ± 0.15 (standard error) in ten adults and 0.64 (95% interval 0.39–0.88) in five additional sleepers from the same dataset. The control, brightness, gives −0.03 ± 0.04. (c) Across all 15 sleepers, the phase slope is 0.59 (95% interval 0.43–0.76) with EEG from the same moment but 0.01 ± 0.02 with time-swapped EEG, a control taken from the same point of another cardiac and respiratory cycle. An artifact that is the same in every heartbeat or breath should persist after this swap. Movement and fluid flow remain possible causes of the shift.

## Supporting evidence

### 1. Simultaneous EEG and MRI of ten adults in non-REM sleep show that MRI phase tracks the magnetic field predicted from frontal slow waves.

Any phase shift from slow waves would be tiny, so functional MRI scans in a public dataset were averaged across 39 hours of sleep to detect such a shift. The magnetic field of the waves was predicted from frontal EEG, assuming a simple frontal source of current, and phase was regressed on this prediction. The resulting slope expresses the measured shift as a fraction of the predicted one. In a split-sample analysis, this slope was 0.56 ± 0.05 in the seven adults used to develop the method (Fig. 2). Applied unchanged to three held-out adults, the method gave a slope of 0.48 ± 0.05, so the association extends beyond the development data. A final analysis of all ten adults, with further corrections, put the slope at 0.67 ± 0.15 (Fig. 2). The shift also behaved as expected in six tests on the held-out adults. In particular, it peaked at zero delay, as a magnetic effect should, whereas the hemodynamic and cerebrospinal fluid oscillations that follow slow waves [[9]](#ref-9) lag by seconds. Together, the slopes and the timing support a phase shift that is locked to slow waves in these recordings.

![Bars between no MRI phase shift at 0 and the EEG-predicted shift at 1 show slopes of 0.56 in seven development adults, 0.48 in three held-out adults and 0.67 in all ten.](figures/ev-phase-chart.svg)

**Fig. 2.** MRI phase tracks the magnetic field predicted from frontal EEG slow waves. EEG and MRI were recorded simultaneously during sleep. Regression slopes express the measured shift as a fraction of the predicted shift. Slopes were 0.56 ± 0.05 in seven adults used for method development, 0.48 ± 0.05 in three held-out adults, and 0.67 ± 0.15 in all ten after further corrections. Error bars show standard errors, the first two covering only scanner noise. The held-out shift peaked at zero delay but was not specific to a frontal current source.

**Limitations.** Correlation with the predicted field does not establish the shift’s source. A smooth map of white matter currents explained most of the slope in held-out adults, leaving 0.10 ± 0.11 for the frontal source.

- **Data** OpenNeuro ds005127; Simultaneous sleep EEG; Overnight sleep fMRI
- **Inputs** OpenNeuro dataset ds005127 provided simultaneous 61-channel EEG and 3-tesla MRI (an ordinary sequence, with phase images reconstructed from raw coil data by the dataset’s authors) from ten healthy adults. Each slept in the scanner for two nights, yielding a total of 39 hours of usable non-REM sleep.
- **Method** MRI phase was regressed on the field that a custom program predicted from frontal EEG slow waves. Timing MRI to EEG delta waves had been proposed before [[10]](#ref-10). In this dataset, a whole-brain image took 3 seconds, but each of its 50 slices (60 milliseconds apart, echo time 36 milliseconds) was matched to the EEG at the time that slice was acquired. Slices were acquired in the order 2, 4, …, 50, 1, 3, …, 49, counted from the bottom, as the magnitude images’ headers state. Heartbeat and breathing, recorded by ECG and a belt (or, without a belt, estimated from the scans), were regressed out. The sign was checked independently of slow waves, using image shifts caused by breathing. The split-sample analysis, its six held-out tests, and the 570 further tests were specified in advance. The further tests reused data already seen, and about 170 of them failed wholly or partly. The corrections in the final analysis were post hoc.
- **Outputs** Phase slopes and their standard errors were obtained for the seven development adults, the three held-out adults, and, in the final analysis, all ten.

### 2. A separate reanalysis of the same dataset finds the phase shift in five additional sleepers and argues against artifacts locked to heartbeat or breathing.

The reanalysis added five sleepers to the original ten adults and predicted the magnetic field from EEG with a different model of the source currents. Across these 15 sleepers, MRI phase again tracked the prediction, with a slope of 0.59 (95% interval 0.43–0.76; Fig. 3). The five additional sleepers alone gave a similar slope of 0.64 (0.39–0.88), and the result held with the frontal source of the original analysis. The association could, however, arise if heartbeat or breathing disturbed the EEG and MRI phase at the same moment. To test this possibility, the EEG recorded during each scan was replaced with EEG from the same point of another cardiac and respiratory cycle. An artifact that is the same in every cycle should persist after this EEG swap. Instead, the slope fell from 0.59 to 0.01 ± 0.02, as expected for a shift locked to slow waves (Figs. 1c, 3). The swap cannot detect artifacts that vary between cycles. However, in a later test with another source model, regressing out over 300 measures of heartbeat and breathing, including changes from beat to beat, did not change that model’s slope.

![Small traces show that swapped EEG shares the scan's point in the heartbeat and breath but not its slow waves, and bars show slopes of 0.64 in five additional sleepers and 0.59 in all 15, but 0.01 with swapped EEG, where an artifact that is the same in every heartbeat or breath should have persisted.](figures/ev-replication-chart.svg)

**Fig. 3.** A reanalysis of the same dataset finds the MRI phase shift in five additional sleepers and argues against artifacts locked to heartbeat or breathing. Idealized traces (left) show the swapped EEG control, taken from the same point of another cardiac and respiratory cycle. Bars (right) show slopes of MRI phase on the EEG-predicted magnetic field. The slope is 0.64 (95% interval 0.39–0.88) in the additional sleepers and 0.59 (0.43–0.76) in all 15. Swapped EEG gives 0.01 ± 0.02, whereas artifacts that are the same in every heartbeat or breath should leave the slope unchanged (dashed bar). Artifacts locked to slow waves remain possible.

**Limitations.** The EEG swap does not exclude artifacts locked to the slow waves themselves, such as tiny movements or deep breaths. In a later post hoc test in 15 sleepers, excluding data within 10 seconds of a deep breath lowered the frontal source’s slope from 0.65 ± 0.11 to 0.60 ± 0.13, so deep breaths probably explain little of that slope, although the slope was higher near them (1.02 ± 0.12). All sleep data came from one scanner and one scan type, so there is no independent-site replication.

- **Data** OpenNeuro ds005127; Simultaneous sleep EEG; Waking visual fMRI
- **Inputs** The reanalysis used simultaneous EEG and 3-tesla MRI from 15 sleepers in OpenNeuro ds005127. The search in waking people used functional MRI alone.
- **Method** MRI phase was regressed on the EEG-predicted field, both across the 15 sleepers and in the five additional sleepers, and the regression was repeated with the swapped EEG. Slow waves that are larger over one hemisphere (lateralized waves) provided the test for movement, which was inconclusive (slope 0.19, 95% interval −0.16 to 0.55).
- **Outputs** A slope and its uncertainty were obtained for the 15 sleepers, the five additional sleepers, the EEG swap, and the lateralized waves.

### 3. MRI magnitude images, analyzed as a control in ten adults, show that brightness does not track the predicted field.

In the final analysis of the original ten adults, regression on the predicted magnetic field gave a slope of −0.03 ± 0.04 for brightness, compared with 0.67 ± 0.15 for phase (Fig. 4). This contrast is expected of a weak neuronal field, although one modeling study predicts brightness changes of up to a few percent and phase shifts that can cancel out [[11]](#ref-11). Two other tests addressed the cause more directly in 15 sleepers, using a detailed source model that estimates the brain’s currents from all EEG channels. First, phase should track a neuronal field only along the one direction that MRI senses. The slope was indeed far larger for this direction (1.43 ± 0.12) than for the two unsensed directions (0.14 ± 0.10 and 0.20 ± 0.06). Second, a field proportional to the currents should shift phase during both halves of each wave, and phase did track both halves. The slope was 1.4 times as large for the negative half-wave as for the positive, compared with a ratio of 1.2 predicted from the unfiltered EEG. In addition, blood oxygenation signals fade steeply with frequency [[12]](#ref-12), whereas the phase shift did not fade between 0.3 and 2.5 Hz. In the original ten adults, the slope was 0.46 ± 0.15 at 0.3–0.6 Hz and 0.70 ± 0.17 at 1.8–2.5 Hz, which argues against blood oxygenation as the cause. Together, these results are compatible with a neuronal field.

![Under a predicted magnetic field that falls and rises, phase dials swing while brain images keep one brightness, and below a dashed bar for the predicted shift of 1, solid bars show a slope of 0.67 ± 0.15 for MRI phase against −0.03 ± 0.04 for brightness, the control, in 10 adults.](figures/ev-specificity-chart.svg)

**Fig. 4.** In ten sleeping adults, MRI phase (signal angle) tracks the magnetic field predicted from EEG, whereas the control, brightness (signal magnitude), does not. At left, idealized drawings follow the field, phase, and brightness over time, with angles exaggerated. At right, solid bars show slopes (± uncertainty) from regression on the predicted field. The slopes are 0.67 ± 0.15 for phase and −0.03 ± 0.04 for brightness. The dashed bar marks the predicted phase shift, a slope of 1. A shift in phase alone is expected of a weak neuronal field, although fluid flow or small movements could also produce such a shift.

**Limitations.** The brightness control cannot distinguish a neuronal field from fluid flow or small movements. A much larger movement-like phase gradient tracked the waves, and the strictest artifact control was inconclusive in held-out adults.

- **Data** OpenNeuro ds005127; Simultaneous sleep EEG; Overnight sleep fMRI
- **Inputs** The controls used EEG, phase images, and magnitude images of the original ten adults, including the three held out, and recordings of 15 sleepers from the same dataset (OpenNeuro ds005127).
- **Method** Brightness was regressed on the field of the frontal source, and phase was fitted for each field direction and each half-wave. Unsensed directions served as negative controls except with the frontal source, whose unsensed (front–back) and sensed fields are similar in shape but opposite in sign. The 15-sleeper analysis was specified after the results for the original ten were known, and the detailed source model was tuned on seven of those ten. The further analysis (15 sleepers, 64 hours of sleep) used all EEG channels to predict the field without fitting to the images. The comparison across frequencies was a post hoc part of the final analysis of ten adults and used the frontal source. Above 2.5 Hz, results differed between source models. The strictest control used a combination of artifact regressors.
- **Outputs** The analyses gave brightness slopes for all ten adults and for the three held out, the strength of fit for each field direction, and a phase slope for each half-wave.

### 4. Maps of each sleeper’s own functional networks predict the phase shift better than average maps, and a related shift appears in waking people after they see letters.

Slow waves look smooth on the scalp, but their currents may follow functional networks, whose layout differs between people. In patients, the correlation pattern of slow potentials recorded on the brain resembled that of spontaneous functional MRI signals, even in deep sleep [[13]](#ref-13). To test whether the currents follow functional networks, the magnetic field’s fine detail was predicted from the EEG and a map of each sleeper’s own networks. In the original ten adults, the measured phase shift was 0.61 times the predicted one (95% interval 0.47–0.74). When maps of own and average networks were fitted together, the slope was 0.57 for own networks and 0.12 for the average networks of the other sleepers (Fig. 5a). In the five additional sleepers, own networks alone gave 0.64 (0.51–0.77). A separate analysis of the same sleepers had also found this link (0.44 ± 0.06; 14 of 15 people). The shift in sleep also had opposite signs on the two walls of the cortical folds, as if current circled inside each wall. Waking people who saw letters and were scanned without EEG on four other scanners showed this pattern too. It appeared within half a second of a letter (Fig. 5b), whereas the blood response peaked at four seconds. The pattern had the same sign in 93 of 119 people and was about as strong in 79 others. Phase may thus carry a trace of cortical currents in waking people as well.

![Two bar charts show that sleepers' own networks predict MRI phase shifts better than average networks and that a related shift appears in waking adults after letters, although another field model found no similar shift.](figures/ev-networks-chart.svg)

**Fig. 5.** Sleepers’ own networks predicted MRI phase shifts better than average networks (post hoc). (a) Slopes in ten sleepers were 0.57 (own) and 0.12 (average) when fitted together. Own networks alone gave 0.61, and 0.64 in five others. (b) In waking adults, a related pattern measured 33 µV·mm per 1% brightness before letters and 345 at 0.1–0.4 seconds afterward. Over 0.1–0.9 seconds, it measured 329 (119 adults) and 324 (79 others). Another field model found no similar shift in 61 held-out adults. Whiskers show 95% intervals.

**Limitations.** The network test was chosen after the results in the original ten adults were known. Analyses of the same letter scans with other models of the field disagree, and one found no similar shift in a held-out group of 61 people. An earlier study found no significant rapid change in MRI phase after visual stimuli in seven people [[14]](#ref-14).

- **Data** Overnight sleep fMRI; Simultaneous sleep EEG; Waking visual fMRI
- **Inputs** The sleep analyses used simultaneous EEG and 3-tesla MRI from the original ten adults and the five additional sleepers (ds005127). The letter task used functional MRI alone, from 198 waking adults on four other 3-tesla scanners (ds008792).
- **Method** Functional networks were mapped from correlations in image brightness, and MRI phase was regressed on the magnetic field predicted from these maps and the EEG. This network test was post hoc. For the letter task, the field was predicted from the folds of the cortex whose brightness responded to letters. The code was rerun independently on the five additional sleepers and on 79 waking people whose data were not seen during development.
- **Outputs** The analyses gave phase slopes for each sleeper’s own networks and for average networks, along with the strength, sign, and timing of the pattern in the cortical folds.

## Potential follow-ups

*If the magnetic field of slow waves in the sleeping human brain shifts MRI phase…*

1. **Does each brain region’s slow-wave current set the size of its own blood-flow response?** Waves of blood flow may help clear waste from the sleeping brain, but what controls them is unsettled. In humans, neural slow waves precede blood-flow oscillations coupled to cerebrospinal fluid flow [[9]](#ref-9), yet brain-wide arousal signals might trigger all three. In monkey visual cortex, blood responses track local electrical activity in a site-specific way [[15]](#ref-15), and within each human brain region they might grow with the currents that shift MRI phase. Such coupling could mean that each region’s slow waves help regulate its own fluid exchange.
2. **Do slow waves arising near the lateral sulci begin in the buried insula or in the overlying cortex?** Where slow waves start may reveal what pushes the cortex into deep sleep. In humans, scalp waves start more often in prefrontal regions [[16]](#ref-16), yet EEG modeling finds diffuse hot spots of origin around the lateral sulci [[17]](#ref-17), the folds hiding the insula. Averaged MRI phase, which indicated where currents flowed [[18]](#ref-18) in isolated turtle cerebellum, is measurable at depth and might reveal insular currents preceding those in overlying cortex. That order could mean that the insula, which senses bodily states, helps launch slow waves.
3. **Does the shift grow with echo time?** The sleep scans had a single echo time. Multi-echo scans could tell a magnetic field from flow, because a shift caused by a field grows with echo time, whereas one caused by flow generally does not. Reversing the imaging gradients should also flip only the shift caused by flow.

## References

1. <a id="ref-1"></a>Bodurka & Bandettini 2002, Magnetic Resonance in Medicine. “Toward direct mapping of neuronal activity: MRI detection of ultraweak, transient magnetic field changes.” MRI detected brief fields as small as 200 picotesla from current-carrying wires in a phantom. [Link](https://doi.org/10.1002/mrm.10159)
2. <a id="ref-2"></a>Petridou et al. 2006, Proceedings of the National Academy of Sciences. “Direct magnetic resonance detection of neuronal electrical activity.” In rat brain cultures with no blood supply, MR measurements correlated with field potential recordings before and after neuronal activity was blocked. [Link](https://doi.org/10.1073/pnas.0603219103)
3. <a id="ref-3"></a>Luo et al. 2011, Magnetic Resonance in Medicine. “Modeling neuronal current MRI signal with human neuron.” A model of human cortex predicted that evoked activity is too weak to detect, but that spontaneous activity might shift MRI phase detectably. [Link](https://doi.org/10.1002/mrm.22764)
4. <a id="ref-4"></a>Roth 2023, Sensors. “Can MRI Be Used as a Sensor to Record Neural Activity?” This review judged the isolated turtle cerebellum study possibly the best evidence yet for direct neuronal current detection. [Link](https://pmc.ncbi.nlm.nih.gov/articles/PMC9918955/)
5. <a id="ref-5"></a>Chow et al. 2021, IEEE Access. “Investigating the Axonal Magnetic Fields Corresponding to Delta and Theta Waves in the Human Brain Using Direct Detection MRI.” In 3-tesla echo-planar scans of 15 volunteers with closed eyes, the authors reported the magnetic fields of delta and theta waves. [Link](https://doi.org/10.1109/access.2021.3120711)
6. <a id="ref-6"></a>Sundaram et al. 2010, Magnetic Resonance in Medicine. “Fast human brain magnetic resonance responses associated with epileptiform spikes.” Reported MRI phase and magnitude changes concurrent with EEG spikes in epilepsy. [Link](https://doi.org/10.1002/mrm.22561)
7. <a id="ref-7"></a>Konn et al. 2004, Magnetic Resonance Imaging. “Initial attempts at directly detecting alpha wave activity in the brain using MRI.” The study made initial attempts to detect alpha wave activity in the human brain directly with MRI, and its data were consistent with detection in three of four people. [Link](https://doi.org/10.1016/j.mri.2004.10.012)
8. <a id="ref-8"></a>Mandelkow et al. 2007, NeuroImage. “Heart beats brain: The problem of detecting alpha waves by neuronal current imaging in joint EEG–MRI experiments.” Simultaneous EEG and MRI showed no sign of alpha waves, and heartbeat artifacts affected both signals. [Link](https://doi.org/10.1016/j.neuroimage.2007.04.034)
9. <a id="ref-9"></a>Fultz et al. 2019, Science. “Coupled electrophysiological, hemodynamic, and cerebrospinal fluid oscillations in human sleep.” Simultaneous EEG and accelerated fMRI in sleeping humans showed neural slow waves during NREM sleep were followed by hemodynamic oscillations coupled to macroscopic CSF flow waves. [Link](https://doi.org/10.1126/science.aax5440)
10. <a id="ref-10"></a>Voss 2018, arXiv. “Hypersampling of pseudo-periodic signals by analytic phase projection.” Proposed using EEG rhythms, including delta waves, as a timing reference for slowly sampled MRI. [Link](https://doi.org/10.48550/arXiv.1804.10650)
11. <a id="ref-11"></a>Xue et al. 2006, NeuroImage. “Direct MRI detection of neuronal magnetic fields in the brain: Theoretical modeling.” Modeled MRI magnitude and phase changes from the magnetic fields of synchronously active dendrites and axons. [Link](https://doi.org/10.1016/j.neuroimage.2005.12.041)
12. <a id="ref-12"></a>Lewis et al. 2016, Proceedings of the National Academy of Sciences. “Fast fMRI can detect oscillatory neural activity in humans.” Blood oxygenation signals followed visual stimuli at up to 0.75 Hz, where they were about 1.5% as large as at 0.2 Hz. [Link](https://doi.org/10.1073/pnas.1608117113)
13. <a id="ref-13"></a>He et al. 2008, Proceedings of the National Academy of Sciences. “Electrophysiological correlates of the brain's intrinsic large-scale functional architecture.” Slow cortical potentials recorded on the human brain had a correlation structure similar to that of spontaneous fMRI fluctuations across wakefulness, slow-wave sleep, and REM sleep. [Link](https://doi.org/10.1073/pnas.0807010105)
14. <a id="ref-14"></a>Chu et al. 2004, NeuroImage. “Hunting for neuronal currents: absence of rapid MRI signal changes during visual-evoked response.” At 3 tesla, visual stimuli produced a clear blood oxygenation response but no significant rapid change in MRI phase or brightness. [Link](https://doi.org/10.1016/j.neuroimage.2004.07.003)
15. <a id="ref-15"></a>Logothetis et al. 2001, Nature. “Neurophysiological investigation of the basis of the fMRI signal.” In monkey visual cortex, local field potentials gave a better estimate of the blood-oxygen MRI response than did multiunit spiking. [Link](https://doi.org/10.1038/35084005)
16. <a id="ref-16"></a>Massimini et al. 2004, Journal of Neuroscience. “The Sleep Slow Oscillation as a Traveling Wave.” In high-density EEG of sleeping humans, slow oscillations originated more frequently in prefrontal–orbitofrontal regions and traveled over the scalp from front to back. [Link](https://doi.org/10.1523/jneurosci.1318-04.2004)
17. <a id="ref-17"></a>Murphy et al. 2009, Proceedings of the National Academy of Sciences. “Source modeling sleep slow waves.” Source modeling of high-density EEG found that individual slow waves had distinct cortical origins, which together formed diffuse hot spots centered on the lateral sulci. [Link](https://doi.org/10.1073/pnas.0807933106)
18. <a id="ref-18"></a>Sundaram et al. 2016, NeuroImage. “Direct neural current imaging in an intact cerebellum with magnetic resonance imaging.” In stimulated, isolated turtle cerebellum, MRI phase shifts matched the time course of local field potentials, and the distribution of neuronal current was estimated from an averaged phase map. [Link](https://doi.org/10.1016/j.neuroimage.2016.01.059)

## Data

### Overnight sleep fMRI

Overnight 3-tesla fMRI runs with phase images from sleeping healthy adults

- [ds005127](https://openneuro.org/datasets/ds005127)

### Simultaneous sleep EEG

61-channel EEG recorded during the same overnight scans, with sleep staging

- [ds005127](https://openneuro.org/datasets/ds005127)

### Waking visual fMRI

Waking fMRI during a letter task without EEG; 61 people held out

- [ds008792](https://openneuro.org/datasets/ds008792)

### Acknowledgment

The core facility MAFIL of CEITEC, supported by the Czech-BioImaging large RI project (LM2023050), is acknowledged for its support with obtaining scientific data presented on this page.

### Acknowledgment

Overnight sleep fMRI: Picchioni, Duyn, and de Zwart (CC BY 4.0), doi:10.18112/openneuro.ds005127.v2.0.3; depositors’ paper, doi:10.1016/j.jneumeth.2018.09.019.

## Topics

Vertebrates · Humans · Signaling and physiology · Neuroscience · Mammals · Magnetic resonance imaging · sleep slow waves · simultaneous EEG-fMRI · neuronal current MRI · Healthy adult humans, non-REM sleep · Human biology

## Related conjectures

- [Five inner-ear hair-cell genes that humans lack may have been lost together repeatedly in other mammals](../273-hair-cell-gene-loss-in-mammals/README.md)
- [Most olfactory receptors in sharks may belong to a largely overlooked GPR139-like family](../022-shark-olfactory-receptors/README.md)
- [A common human frameshift may reduce and shorten the long form of the muscle protein sarcalumenin](../281-sarcalumenin-frameshift/README.md)
- [Weak selection or gene conversion may maintain a two-turn DNA sequence periodicity in some *Bacteroidales*](../../5-genome-rearrangement/237-two-turn-dna-periodicity/README.md)

## Versions

- December 19, 2026 (public release 2, source version 3): Added earlier work on neuronal current MRI, details of the method and the outcomes of further tests, following feedback from readers. Corrected what the EEG swap shows.
- December 17, 2026 (public release 1, source version 2)

---

*Source: <https://conjectures.claude.com/genome-gazing/233>. Generated from [`data/c/233/v3/page.json`](../../../data/c/233/v3/page.json).*
