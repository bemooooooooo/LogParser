package stats

type Statistic struct {
	Quantity        int
	QuantityByLevel map[string]int
	// Web
	QuantityByStatusCode map[int]int
	TopRequests          map[string]int
}

func NewStatistic() *Statistic {
	return &Statistic{
		Quantity:             0,
		QuantityByLevel:      make(map[string]int),
		QuantityByStatusCode: make(map[int]int),
		TopRequests:          make(map[string]int),
	}
}

func (s Statistic) GetQuantityByLevel() map[string]int {
	return s.QuantityByLevel
}

func (s Statistic) GetFrequencyByLevel() map[string]float32 {
	result := make(map[string]float32)
	for k, v := range s.QuantityByLevel {
		result[k] = float32(v / s.Quantity)
	}
	return result
}

func (s Statistic) GetQuantityByStatusCode() map[int]int {
	return s.QuantityByStatusCode
}

func (s Statistic) GetFrequencyByStatusCode() map[int]float32 {
	result := make(map[int]float32)
	for k, v := range s.QuantityByStatusCode {
		result[k] = float32(v / s.Quantity)
	}
	return result
}

func (s Statistic) GetTopRequest() (string, int) {
	var max int
	var result string
	for k, v := range s.TopRequests {
		if v > max {
			max = v
			result = k
		}
	}
	return result, max
}
