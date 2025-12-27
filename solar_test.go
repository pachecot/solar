package solar

import (
	"math"
	"testing"
	"time"

	"github.com/pachecot/angle"
	"github.com/pachecot/julian"
)

const epsilon = 0.000000001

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
				t.Errorf("SunTrueAnomaly() = %v, want %v", got, tt.want)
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
	loc := GeoLocation{
		Longitude: angle.Degrees(-71.72058014708868),
		Latitude:  angle.Degrees(42.529921643109844),
	}
	type args struct {
		lt        LocalTime
		tz_offset time.Duration
	}
	tests := []struct {
		name string
		args args
		want SolarTime
	}{
		{
			"1",
			args{LocalTime{loc, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, -5 * time.Hour},
			SolarTime{daysDuration(0.30324335272), daysDuration(0.68329110280)},
		},
		{
			"2",
			args{LocalTime{loc, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, -5 * time.Hour},
			SolarTime{daysDuration(0.29244698555), daysDuration(0.70814717658)},
		},
		{
			"3",
			args{LocalTime{loc, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, -5 * time.Hour},
			SolarTime{daysDuration(0.26471508172), daysDuration(0.73399242402)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.args.lt.SolarTime(tt.args.tz_offset)
			// if !equalDuration(got.Noon, tt.want.Noon) {
			// 	t.Errorf("LocalSolarTime().Noon = %v, want %v", got.Noon, tt.want.Noon)
			// }
			if !equalDuration(got.Sunrise, tt.want.Sunrise) {
				t.Errorf("LocalSolarTime().Sunrise = %v, want %v", got.Sunrise, tt.want.Sunrise)
			}
			if !equalDuration(got.Sunset, tt.want.Sunset) {
				t.Errorf("LocalSolarTime().Sunset = %v, want %v", got.Sunset, tt.want.Sunset)
			}
			// if !equalDuration(got.Duration, tt.want.Duration) {
			// 	t.Errorf("LocalSolarTime().Duration = %v, want %v", got.Duration, tt.want.Duration)
			// }
			// length := got.Sunset - got.Sunrise
			// noon := got.Sunrise + length/2
			// if !equalDuration(got.Noon, noon) {
			// 	t.Errorf("Noon should be between sunrise and sunset = %v, want %v", got.Noon, noon)
			// }
			// if !equalDuration(got.Duration, length) {
			// 	t.Errorf("Duration should be the time between sunrise and sunset = %v, want %v", got.Duration, length)
			// }
		})
	}
}

func TestTrueSolarTime(t *testing.T) {
	loc := GeoLocation{
		Latitude:  angle.Degrees(42.529921643109844),
		Longitude: angle.Degrees(-71.72058014708868),
	}
	tests := []struct {
		name string
		args LocalTime
		want time.Duration
	}{
		{"1", LocalTime{loc, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, minutesDuration(729.695192022)},
		{"2", LocalTime{loc, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, minutesDuration(719.572203269)},
		{"3", LocalTime{loc, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, minutesDuration(720.930595866)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.args.TrueSolarTime(); !equalDuration(got, tt.want) {
				t.Errorf("TrueSolarTime() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHourAngle(t *testing.T) {
	loc := GeoLocation{
		Latitude:  angle.Degrees(42.529921643109844),
		Longitude: angle.Degrees(-71.72058014708868),
	}
	type args struct {
		loc GeoLocation
		jd  julian.Date
	}
	tests := []struct {
		name string
		args LocalTime
		want angle.Angle
	}{
		{"1", LocalTime{loc, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(2.4237980055)},
		{"2", LocalTime{loc, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(-0.1069491828)},
		{"3", LocalTime{loc, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(0.2326489664)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.args.HourAngle(); !tt.want.Equal(got) {
				t.Errorf("HourAngle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolarZenithAngle(t *testing.T) {
	loc := GeoLocation{
		Latitude:  angle.Degrees(42.529921643109844),
		Longitude: angle.Degrees(-71.72058014708868),
	}
	type args struct {
		loc GeoLocation
		jd  julian.Date
	}
	tests := []struct {
		name string
		args LocalTime
		want angle.Angle
	}{
		{"1", LocalTime{loc, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(65.57075050)},
		{"2", LocalTime{loc, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(59.64121094)},
		{"3", LocalTime{loc, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(49.75331556)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.args.SolarZenithAngle(); !tt.want.Equal(got) {
				t.Errorf("SolarZenithAngle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolarElevationAngle(t *testing.T) {
	loc := GeoLocation{
		Latitude:  angle.Degrees(42.529921643109844),
		Longitude: angle.Degrees(-71.72058014708868),
	}
	type args struct {
		loc GeoLocation
		jd  julian.Date
	}
	tests := []struct {
		name string
		args LocalTime
		want angle.Angle
	}{
		{"1", LocalTime{loc, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(24.42924950)},
		{"2", LocalTime{loc, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(30.35878906)},
		{"3", LocalTime{loc, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(40.24668444)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.args.SolarElevationAngle(); !tt.want.Equal(got) {
				t.Errorf("SolarElevationAngle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestApproxAtmosphericRefraction(t *testing.T) {
	loc := GeoLocation{
		Latitude:  angle.Degrees(42.529921643109844),
		Longitude: angle.Degrees(-71.72058014708868),
	}
	type args struct {
		loc GeoLocation
		jd  julian.Date
	}
	tests := []struct {
		name string
		args LocalTime
		want angle.Angle
	}{
		{"1", LocalTime{loc, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(0.03532353)},
		{"2", LocalTime{loc, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(0.02745704)},
		{"3", LocalTime{loc, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(0.01903426)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.args.ApproxAtmosphericRefraction(); !tt.want.Equal(got) {
				t.Errorf("ApproxAtmosphericRefraction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolarElevationCorrected(t *testing.T) {
	loc := GeoLocation{
		Latitude:  angle.Degrees(42.529921643109844),
		Longitude: angle.Degrees(-71.72058014708868),
	}
	type args struct {
		loc GeoLocation
		jd  julian.Date
	}
	tests := []struct {
		name string
		args LocalTime
		want angle.Angle
	}{
		{"1", LocalTime{loc, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(24.46457303)},
		{"2", LocalTime{loc, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(30.38624610)},
		{"3", LocalTime{loc, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(40.26571869)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.args.SolarElevationCorrected(); !tt.want.Equal(got) {
				t.Errorf("SolarElevationCorrected() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolarAzimuthAngle(t *testing.T) {
	loc := GeoLocation{
		Latitude:  angle.Degrees(42.529921643109844),
		Longitude: angle.Degrees(-71.72058014708868),
	}
	type args struct {
		loc GeoLocation
		jd  julian.Date
	}
	tests := []struct {
		name string
		args LocalTime
		want angle.Angle
	}{
		{"1", LocalTime{loc, julian.NewDate(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(182.450473417)},
		{"2", LocalTime{loc, julian.NewDate(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(179.881541527)},
		{"3", LocalTime{loc, julian.NewDate(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(180.302387420)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.args.SolarAzimuthAngle(); !tt.want.Equal(got) {
				t.Errorf("SolarAzimuthAngle() = %v, want %v", got, tt.want)
			}
		})
	}
}
