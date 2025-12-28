package solar

import (
	"math"
	"testing"
	"time"

	"github.com/pachecot/angle"
	"github.com/pachecot/julian"
)

const epsilon = 0.000000001

const (
	// Constitution Marina, Constitution Plaza, Boston, MA 02129, United States of America
	latitude  = 42.37
	longitude = -71.03
)

func equalFloat(got, want float64) bool {
	if got == want {
		return true
	}
	if want == 0 {
		return math.Abs(got) < epsilon
	}
	return math.Abs(got-want) < math.Abs(want)*epsilon
}

func equalDuration(got, want time.Duration) bool {
	return (got - want).Truncate(time.Millisecond) == 0
}

func minutesDuration(minutes float64) time.Duration {
	return time.Duration(minutes * float64(time.Minute.Nanoseconds()))
}

func daysDuration(day float64) time.Duration {
	return time.Duration(day * float64(24*time.Hour.Nanoseconds()))
}

func TestGeometricMeanLongitudeSun(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(280.825781329)},
		{"2", args{julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(311.380849597)},
		{"3", args{julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(339.9646231388)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GeometricMeanLongitudeSun(tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("GeometricMeanLongitudeSun() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGeomMeanAnomalySun(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7557.544495244)},
		{"2", args{julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7588.098103925)},
		{"3", args{julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7616.680512046)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GeometricMeanAnomalySun(tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("GeomMeanAnomalySun() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEccentricityEarthOrbit(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, 0.016700},
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EccentricityEarthOrbit(tt.args.jd); equalFloat(got, tt.want) {
				t.Errorf("EccentricityEarthOrbit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSunEquationOfCenter(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, -0.08373389},
		{"2", args{julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, 0.91817230},
		{"3", args{julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, 1.61745402},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SunEquationOfCenter(tt.args.jd); equalFloat(got, tt.want) {
				t.Errorf("SunEquationOfCenter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSunTrueLongitude(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(280.74204744)},
		{"2", args{julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(312.29902189)},
		{"3", args{julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(341.58207716)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SunTrueLongitude(tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("SunTrueLongitude() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSunTrueAnomaly(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7557.460761353)},
		{"2", args{julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7589.016276222)},
		{"3", args{julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7618.297966068)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SunTrueAnomaly(tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("SunTrueAnomaly() = %v, want %v", got.Degrees(), tt.want.Degrees())
			}
		})
	}
}

func TestSunRadiusVector(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, 0.98331664},
		{"2", args{julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, 0.98533232},
		{"3", args{julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, 0.99102493},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SunRadiusVector(tt.args.jd); equalFloat(got, tt.want) {
				t.Errorf("SunRadiusVector() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSunApparentLongitude(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(280.731626328)},
		{"2", args{julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(312.288583192)},
		{"3", args{julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(341.571625529)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SunApparentLongitude(tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("SunApparentLongitude() = %v, want %v, diff  %v", got, tt.want, tt.want-got)
			}
		})
	}
}

func TestMeanObliqueEcliptic(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(23.436690201)},
		{"2", args{julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(23.436679164)},
		{"3", args{julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(23.436668839)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MeanObliqueEcliptic(tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("MeanObliqueEcliptic() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestObliqueCorr(t *testing.T) {
	tests := []struct {
		name string
		jd   julian.Date
		want angle.Angle
	}{
		{"1", julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), angle.Degrees(23.436324993)},
		{"2", julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), angle.Degrees(23.436386691)},
		{"3", julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), angle.Degrees(23.436444628)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ObliqueCorr(tt.jd); !tt.want.Equal(got) {
				t.Errorf("ObliqueCorr() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSunRightAscension(t *testing.T) {
	tests := []struct {
		name string
		jd   julian.Date
		want angle.Angle
	}{
		{"1", julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), angle.Degrees(-78.328862124)},
		{"2", julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), angle.Degrees(-45.248879716)},
		{"3", julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), angle.Degrees(-16.999281539)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SunRightAscension(tt.jd); !tt.want.Equal(got) {
				t.Errorf("SunRightAscension() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSunDeclination(t *testing.T) {
	tests := []struct {
		name string
		jd   julian.Date
		want angle.Angle
	}{
		{"1", julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), angle.Degrees(-23.0026331)},
		{"2", julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), angle.Degrees(-17.1112078)},
		{"3", julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), angle.Degrees(-7.2229415)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SunDeclination(tt.jd); !tt.want.Equal(got) {
				t.Errorf("SunDeclination() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFractionalYear(t *testing.T) {
	tests := []struct {
		name string
		jd   julian.Date
		want float64
	}{
		{"1", julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), 0.043023329},
		{"2", julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), 0.043023562},
		{"3", julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), 0.043023780},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FractionalYear(tt.jd); equalFloat(got, tt.want) {
				t.Errorf("FractionalYear() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEquationOfTime(t *testing.T) {
	type args struct {
		jd julian.Date
	}
	tests := []struct {
		name string
		args args
		want time.Duration
	}{
		{"1", args{julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, minutesDuration(-3.42248739)},
		{"2", args{julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, minutesDuration(-13.54547614)},
		{"3", args{julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, minutesDuration(-12.18708355)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EquationOfTime(tt.args.jd); !equalDuration(got, tt.want) {
				t.Errorf("EquationOfTime() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLocalSolarTime(t *testing.T) {
	Latitude := angle.Degrees(latitude)
	Longitude := angle.Degrees(longitude)
	type args struct {
		lt Location
		jd julian.Date
	}
	type SolarTime struct {
		Sunrise time.Duration
		Sunset  time.Duration
	}
	tests := []struct {
		name string
		args args
		want SolarTime
	}{
		{
			"1",
			args{Location{Latitude, Longitude, -5 * time.Hour}, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)},
			SolarTime{daysDuration(0.30096207), daysDuration(0.68173583)},
		},
		{
			"2",
			args{Location{Latitude, Longitude, -5 * time.Hour}, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)},
			SolarTime{daysDuration(0.290277181), daysDuration(0.70648042)},
		},
		{
			"3",
			args{Location{Latitude, Longitude, -5 * time.Hour}, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)},
			SolarTime{daysDuration(0.26270102), daysDuration(0.73216993)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sunrise, sunset := tt.args.lt.SunTimes(tt.args.jd)
			if !equalDuration(sunrise, tt.want.Sunrise) {
				t.Errorf("LocalSolarTime().Sunrise = %v, want %v", sunrise.Hours()/24, tt.want.Sunrise.Hours()/24)
			}
			if !equalDuration(sunset, tt.want.Sunset) {
				t.Errorf("LocalSolarTime().Sunset = %v, want %v", sunset.Hours()/24, tt.want.Sunset.Hours()/24)
			}
		})
	}
}

func TestTrueSolarTime(t *testing.T) {
	Latitude := angle.Degrees(latitude)
	Longitude := angle.Degrees(longitude)
	tests := []struct {
		name string
		loc  Location
		jd   julian.Date
		want time.Duration
	}{
		{"1", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), minutesDuration(732.457512834)},
		{"2", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), minutesDuration(722.334524081)},
		{"3", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), minutesDuration(723.692916678)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.TrueSolarTime(tt.jd); !equalDuration(got, tt.want) {
				t.Errorf("TrueSolarTime() = %v, want %v", got.Minutes(), tt.want.Minutes())
			}
		})
	}
}

func TestHourAngle(t *testing.T) {
	Latitude := angle.Degrees(latitude)
	Longitude := angle.Degrees(longitude)
	tests := []struct {
		name string
		loc  Location
		jd   julian.Date
		want angle.Angle
	}{
		{"1", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), angle.Degrees(3.1143782085)},
		{"2", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), angle.Degrees(0.5836310202)},
		{"3", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), angle.Degrees(0.9232291694)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.HourAngle(tt.jd); !tt.want.Equal(got) {
				t.Errorf("HourAngle() = %v, want %v", got.Degrees(), tt.want.Degrees())
			}
		})
	}
}

func TestSolarZenithAngle(t *testing.T) {
	Latitude := angle.Degrees(latitude)
	Longitude := angle.Degrees(longitude)
	tests := []struct {
		name string
		loc  Location
		jd   julian.Date
		want angle.Angle
	}{
		{"1", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), angle.Degrees(65.43592398)},
		{"2", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), angle.Degrees(59.48364422)},
		{"3", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), angle.Degrees(49.60010062)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.SolarZenith(tt.jd); !tt.want.Equal(got) {
				t.Errorf("SolarZenithAngle() = %v, want %v", got.Degrees(), tt.want.Degrees())
			}
		})
	}
}

func TestSolarElevationAngle(t *testing.T) {
	Latitude := angle.Degrees(latitude)
	Longitude := angle.Degrees(longitude)
	tests := []struct {
		name string
		loc  Location
		jd   julian.Date
		want angle.Angle
	}{
		{"1", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), angle.Degrees(24.56407602)},
		{"2", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), angle.Degrees(30.51635578)},
		{"3", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), angle.Degrees(40.39989938)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.SolarElevation(tt.jd); !tt.want.Equal(got) {
				t.Errorf("SolarElevationAngle() = %v, want %v", got.Degrees(), tt.want.Degrees())
			}
		})
	}
}

func TestApproxAtmosphericRefraction(t *testing.T) {
	Latitude := angle.Degrees(latitude)
	Longitude := angle.Degrees(longitude)
	tests := []struct {
		name string
		loc  Location
		jd   julian.Date
		want angle.Angle
	}{
		{"1", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), angle.Degrees(0.03510644)},
		{"2", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), angle.Degrees(0.02728591)},
		{"3", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), angle.Degrees(0.01893171)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.ApproxAtmosphericRefraction(tt.jd); !tt.want.Equal(got) {
				t.Errorf("ApproxAtmosphericRefraction() = %v, want %v", got.Degrees(), tt.want.Degrees())
			}
		})
	}
}

func TestSolarElevationCorrected(t *testing.T) {
	Latitude := angle.Degrees(latitude)
	Longitude := angle.Degrees(longitude)
	tests := []struct {
		name string
		loc  Location
		jd   julian.Date
		want angle.Angle
	}{
		{"1", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), angle.Degrees(24.59918245)},
		{"2", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), angle.Degrees(30.54364168)},
		{"3", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), angle.Degrees(40.41883108)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.SolarElevationCorrected(tt.jd); !tt.want.Equal(got) {
				t.Errorf("SolarElevationCorrected() = %v, want %v", got.Degrees(), tt.want.Degrees())
			}
		})
	}
}

func TestSolarAzimuthAngle(t *testing.T) {
	Latitude := angle.Degrees(latitude)
	Longitude := angle.Degrees(longitude)
	tests := []struct {
		name string
		loc  Location
		jd   julian.Date
		want angle.Angle
	}{
		{"1", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local), angle.Degrees(183.152048768)},
		{"2", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local), angle.Degrees(180.647486130)},
		{"3", Location{Latitude, Longitude, 0}, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local), angle.Degrees(181.202735412)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.SolarAzimuth(tt.jd); !tt.want.Equal(got) {
				t.Errorf("SolarAzimuthAngle() = %v, want %v", got.Degrees(), tt.want.Degrees())
			}
		})
	}
}
