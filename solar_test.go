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

func TestGeometricMeanLongitudeSun(t *testing.T) {
	type args struct {
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(280.825781329)},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(311.380849597)},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(339.9646231388)},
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
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7557.544495244)},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7588.098103925)},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7616.680512046)},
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
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, 0.016700},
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
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, -0.08373389},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, 0.91817230},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, 1.61745402},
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
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(280.74204744)},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(312.29902189)},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(341.58207716)},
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
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7557.460761353)},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7589.016276222)},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(7618.297966068)},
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
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, 0.98331664},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, 0.98533232},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, 0.99102493},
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
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(280.731626328)},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(312.288583192)},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(341.571625529)},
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
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(23.436690201)},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(23.436679164)},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(23.436668839)},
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
	type args struct {
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(23.436324993)},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(23.436386691)},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(23.436444628)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ObliqueCorr(tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("ObliqueCorr() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSunRightAscension(t *testing.T) {
	type args struct {
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(-78.328862124)},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(-45.248879716)},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(-16.999281539)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SunRightAscension(tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("SunRightAscension() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSunDeclination(t *testing.T) {
	type args struct {
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(-23.0026331)},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(-17.1112078)},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(-7.2229415)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SunDeclination(tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("SunDeclination() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFractionalYear(t *testing.T) {
	type args struct {
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, 0.043023329},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, 0.043023562},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, 0.043023780},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FractionalYear(tt.args.jd); equalFloat(got, tt.want) {
				t.Errorf("FractionalYear() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEquationOfTime(t *testing.T) {
	type args struct {
		jd julian.Julian
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{"1", args{julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, -3.42248739},
		{"2", args{julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, -13.54547614},
		{"3", args{julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, -12.18708355},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EquationOfTime(tt.args.jd); !equalFloat(got, tt.want) {
				t.Errorf("EquationOfTime() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLocalSolarTime(t *testing.T) {
	loc := GeoLocation{angle.Degrees(-71.72058014708868), angle.Degrees(42.529921643109844)}
	type args struct {
		loc       GeoLocation
		jd        julian.Julian
		tz_offset int
	}
	tests := []struct {
		name string
		args args
		want SolarTime
	}{
		{"1", args{loc, julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local), -5}, SolarTime{0.49326722776, 0.30324335272, 0.68329110280, 547.2687601}},
		{"2", args{loc, julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local), -5}, SolarTime{0.50029708106, 0.29244698555, 0.70814717658, 598.6082751}},
		{"3", args{loc, julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local), -5}, SolarTime{0.49935375287, 0.26471508172, 0.73399242402, 675.7593729}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LocalSolarTime(tt.args.loc, tt.args.jd, tt.args.tz_offset)
			if !equalFloat(got.SolarNoon, tt.want.SolarNoon) {
				t.Errorf("LocalSolarTime().SolarNoon = %v, want %v", got.SolarNoon, tt.want.SolarNoon)
			}
			if !equalFloat(got.SunriseTime, tt.want.SunriseTime) {
				t.Errorf("LocalSolarTime().SunriseTime = %v, want %v", got.SunriseTime, tt.want.SunriseTime)
			}
			if !equalFloat(got.SunsetTime, tt.want.SunsetTime) {
				t.Errorf("LocalSolarTime().SunsetTime = %v, want %v", got.SunsetTime, tt.want.SunsetTime)
			}
			if !equalFloat(got.SunlightDuration, tt.want.SunlightDuration) {
				t.Errorf("LocalSolarTime().SunlightDuration = %v, want %v", got.SunlightDuration, tt.want.SunlightDuration)
			}
		})
	}
}

func TestTrueSolarTime(t *testing.T) {
	loc := GeoLocation{angle.Degrees(-71.72058014708868), angle.Degrees(42.529921643109844)}
	type args struct {
		loc GeoLocation
		jd  julian.Julian
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{"1", args{loc, julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, 729.695192022},
		{"2", args{loc, julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, 719.572203269},
		{"3", args{loc, julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, 720.930595866},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TrueSolarTime(tt.args.loc, tt.args.jd); !equalFloat(got, tt.want) {
				t.Errorf("TrueSolarTime() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHourAngle(t *testing.T) {
	loc := GeoLocation{angle.Degrees(-71.72058014708868), angle.Degrees(42.529921643109844)}
	type args struct {
		loc GeoLocation
		jd  julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{loc, julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(2.4237980055)},
		{"2", args{loc, julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(-0.1069491828)},
		{"3", args{loc, julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(0.2326489664)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HourAngle(tt.args.loc, tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("HourAngle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolarZenithAngle(t *testing.T) {
	loc := GeoLocation{angle.Degrees(-71.72058014708868), angle.Degrees(42.529921643109844)}
	type args struct {
		loc GeoLocation
		jd  julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{loc, julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(65.57075050)},
		{"2", args{loc, julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(59.64121094)},
		{"3", args{loc, julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(49.75331556)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SolarZenithAngle(tt.args.loc, tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("SolarZenithAngle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolarElevationAngle(t *testing.T) {
	loc := GeoLocation{angle.Degrees(-71.72058014708868), angle.Degrees(42.529921643109844)}
	type args struct {
		loc GeoLocation
		jd  julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{loc, julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(24.42924950)},
		{"2", args{loc, julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(30.35878906)},
		{"3", args{loc, julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(40.24668444)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SolarElevationAngle(tt.args.loc, tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("SolarElevationAngle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestApproxAtmosphericRefraction(t *testing.T) {
	loc := GeoLocation{angle.Degrees(-71.72058014708868), angle.Degrees(42.529921643109844)}
	type args struct {
		loc GeoLocation
		jd  julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{loc, julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(0.03532353)},
		{"2", args{loc, julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(0.02745704)},
		{"3", args{loc, julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(0.01903426)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ApproxAtmosphericRefraction(tt.args.loc, tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("ApproxAtmosphericRefraction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolarElevationCorrected(t *testing.T) {
	loc := GeoLocation{angle.Degrees(-71.72058014708868), angle.Degrees(42.529921643109844)}
	type args struct {
		loc GeoLocation
		jd  julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{loc, julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(24.46457303)},
		{"2", args{loc, julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(30.38624610)},
		{"3", args{loc, julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(40.26571869)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SolarElevationCorrected(tt.args.loc, tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("SolarElevationCorrected() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolarAzimuthAngle(t *testing.T) {
	loc := GeoLocation{angle.Degrees(-71.72058014708868), angle.Degrees(42.529921643109844)}
	type args struct {
		loc GeoLocation
		jd  julian.Julian
	}
	tests := []struct {
		name string
		args args
		want angle.Angle
	}{
		{"1", args{loc, julian.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(182.450473417)},
		{"2", args{loc, julian.Date(2020, 2, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(179.881541527)},
		{"3", args{loc, julian.Date(2020, 3, 1, 12, 0, 0, 0, time.Local)}, angle.Degrees(180.302387420)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SolarAzimuthAngle(tt.args.loc, tt.args.jd); !tt.want.Equal(got) {
				t.Errorf("SolarAzimuthAngle() = %v, want %v", got, tt.want)
			}
		})
	}
}
