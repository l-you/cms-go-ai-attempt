package load

// UpdateMaximumObserved combines all kernel counters stored in this report.
// Maxima need not be simultaneous. This does not validate or accept a partial report.
func (report *Report) UpdateMaximumObserved() {
	var maximum ProcessMemory

	for _, memory := range [...]ProcessMemory{
		report.Baseline.Kernel, report.Warm.Kernel, report.Final.Kernel, report.Sampling.Maximum,
	} {
		maximum.PeakBytes = max(maximum.PeakBytes, memory.PeakBytes)
		maximum.RSSBytes = max(maximum.RSSBytes, memory.RSSBytes)
	}

	report.MaximumObserved = maximum
}
