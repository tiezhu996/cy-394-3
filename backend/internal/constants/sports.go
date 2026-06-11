package constants

import "math"

type SportType string

const (
	Running  SportType = "running"
	Cycling  SportType = "cycling"
	Swimming SportType = "swimming"
	Strength SportType = "strength"
	Yoga     SportType = "yoga"
	JumpRope SportType = "jump_rope"
)

var METValues = map[SportType]float64{
	Running:  9.8,
	Cycling:  7.5,
	Swimming: 8.0,
	Strength: 6.0,
	Yoga:     3.0,
	JumpRope: 12.0,
}

type HeartRateZone string

const (
	FatBurn   HeartRateZone = "fat_burn"
	Aerobic   HeartRateZone = "aerobic"
	Anaerobic HeartRateZone = "anaerobic"
	Resting   HeartRateZone = "resting"
)

var HeartRateZoneLabels = map[HeartRateZone]string{
	FatBurn:   "燃脂",
	Aerobic:   "有氧",
	Anaerobic: "无氧",
	Resting:   "静息",
}

const (
	DefaultAge         = 30
	FatBurnMinRatio    = 0.60
	FatBurnMaxRatio    = 0.70
	AerobicMinRatio    = 0.70
	AerobicMaxRatio    = 0.85
	AnaerobicMinRatio  = 0.85
	AnaerobicMaxRatio  = 1.00
)

func MaxHeartRate(age int) int {
	if age <= 0 {
		age = DefaultAge
	}
	return 220 - age
}

func GetHeartRateZone(heartRate int, age int) HeartRateZone {
	maxHR := float64(MaxHeartRate(age))
	if heartRate <= 0 || maxHR <= 0 {
		return Resting
	}
	ratio := float64(heartRate) / maxHR
	switch {
	case ratio >= AnaerobicMinRatio:
		return Anaerobic
	case ratio >= AerobicMinRatio:
		return Aerobic
	case ratio >= FatBurnMinRatio:
		return FatBurn
	default:
		return Resting
	}
}

func ZoneBounds(zone HeartRateZone, age int) (min int, max int) {
	maxHR := float64(MaxHeartRate(age))
	switch zone {
	case FatBurn:
		return int(math.Round(maxHR * FatBurnMinRatio)), int(math.Round(maxHR * FatBurnMaxRatio))
	case Aerobic:
		return int(math.Round(maxHR * AerobicMinRatio)), int(math.Round(maxHR * AerobicMaxRatio))
	case Anaerobic:
		return int(math.Round(maxHR * AnaerobicMinRatio)), int(math.Round(maxHR * AnaerobicMaxRatio))
	default:
		return 0, int(math.Round(maxHR * FatBurnMinRatio))
	}
}
