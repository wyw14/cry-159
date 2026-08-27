package interlock

import "fmt"

type SolventFault struct {
	Sensor string
	PPM int
	Limit int
}

func (f *SolventFault) Error() string {
	if f == nil {
		return "solvent fault=<nil>"
	}
	return fmt.Sprintf("solvent fault sensor=%s ppm=%d limit=%d", f.Sensor, f.PPM, f.Limit)
}

type SolventDetector struct {
	Sensor string
	Limit int
	Read func() (int, error)
}

func NewSolventDetector(sensor string, limit int, read func() (int, error)) *SolventDetector {
	return &SolventDetector{Sensor: sensor, Limit: limit, Read: read}
}

func (d *SolventDetector) Name() string {
	return d.Sensor
}

func (d *SolventDetector) Check() error {
	ppm, err := d.Read()
	if err != nil {
		return err
	}
	if ppm > d.Limit {
		return &SolventFault{Sensor: d.Sensor, PPM: ppm, Limit: d.Limit}
	}
	var fault *SolventFault
	return fault
}
