package solar

import (
	"math"

	"github.com/pachecot/angle"
	"github.com/pachecot/julian"
)

const (
	min_p_hr  = 60   // minutes per hour
	min_p_day = 1440 // minutes per day
)

type GeoLocation struct {
	Longitude angle.Angle
	Latitude  angle.Angle
}

// SolarTime
type SolarTime struct {

	// SolarNoon Solar Noon (LST)
	SolarNoon float64

	// SunriseTime Sunrise Time (LST)
	SunriseTime float64

	// SunsetTime Sunset Time (LST)
	SunsetTime float64

	// SunlightDuration Sunlight Duration (minutes)
	SunlightDuration float64
}

type LocalTime struct {
	Location GeoLocation
	JD       julian.Julian
}

// GeometricMeanLongitudeSun Geom Mean Longitude Sun (deg)
func GeometricMeanLongitudeSun(jd julian.Julian) angle.Angle {
	jc := jd.Century()

	return angle.Degrees(280.46646 + (36000.76983+0.0003032*jc)*jc).Mod()
}

// GeometricMeanAnomalySun Geom Mean Anomaly Sun (deg)
func GeometricMeanAnomalySun(jd julian.Julian) angle.Angle {
	jc := jd.Century()

	return angle.Degrees(357.52911 + (35999.05029-0.0001537*jc)*jc)
}

// EccentricityEarthOrbit Eccentricity Earth Orbit
func EccentricityEarthOrbit(jd julian.Julian) float64 {
	jc := jd.Century()

	return 0.016708634 - (0.000042037+0.0000001267*jc)*jc
}

// SunEquationOfCenter  Sun Eq of Center
func SunEquationOfCenter(jd julian.Julian) float64 {
	gmaSun := GeometricMeanAnomalySun(jd)
	jc := jd.Century()

	return gmaSun.Sin()*(1.914602-(0.004817+0.000014*jc)*jc) +
		(2*gmaSun).Sin()*(0.019993-0.000101*jc) +
		(3*gmaSun).Sin()*0.000289
}

// SunTrueLongitude Sun True Long (deg)
func SunTrueLongitude(jd julian.Julian) angle.Angle {
	sunEOC := SunEquationOfCenter(jd)
	gmlSun := GeometricMeanLongitudeSun(jd)

	return gmlSun + angle.Degrees(sunEOC)
}

// SunTrueAnomaly Sun True Anomaly (deg)
func SunTrueAnomaly(jd julian.Julian) angle.Angle {
	sunEOC := SunEquationOfCenter(jd)
	gmaSun := GeometricMeanAnomalySun(jd)

	return gmaSun + angle.Degrees(sunEOC)
}

// SunRadiusVector Sun Radius Vector (AUs)
func SunRadiusVector(jd julian.Julian) float64 {
	stAnomaly := SunTrueAnomaly(jd)
	eeo := EccentricityEarthOrbit(jd)

	return (1.000001018 * (1 - eeo*eeo)) / (1 + eeo*stAnomaly.Cos())
}

// SunApparentLongitude Sun Apparent Longitude (deg)
func SunApparentLongitude(jd julian.Julian) angle.Angle {
	jc := jd.Century()
	sunTL := SunTrueLongitude(jd)

	return angle.Degrees(sunTL.Degrees() - 0.00569 - 0.00478*angle.Degrees(125.04-1934.136*jc).Sin())
}

// MeanObliqueEcliptic Mean Oblique Ecliptic (deg)
func MeanObliqueEcliptic(jd julian.Julian) angle.Angle {
	jc := jd.Century()

	return angle.Degrees(23 + (26+(21.448-jc*(46.815+jc*(0.00059-jc*0.001813)))/60)/60)
}

// ObliqueCorr Oblique Corr (deg)
func ObliqueCorr(jd julian.Julian) angle.Angle {
	jc := jd.Century()
	moe := MeanObliqueEcliptic(jd)

	return moe + angle.Degrees(0.00256*angle.Degrees(125.04-1934.136*jc).Cos())
}

// SunRightAscension Sun Right Ascension (deg)
func SunRightAscension(jd julian.Julian) angle.Angle {
	oc := ObliqueCorr(jd)
	sunAL := SunApparentLongitude(jd)

	return angle.Atan2(oc.Cos()*sunAL.Sin(), sunAL.Cos())
}

// sunDeclination Sun Declination (deg)
func SunDeclination(jd julian.Julian) angle.Angle {
	oc := ObliqueCorr(jd)
	sunAL := SunApparentLongitude(jd)

	return angle.Asin(oc.Sin() * sunAL.Sin())
}

// var y
func FractionalYear(jd julian.Julian) float64 {
	oc := ObliqueCorr(jd)
	x := (oc / 2).Tan()
	return x * x
}

// EquationOfTime Equation of Time (minutes)
func EquationOfTime(jd julian.Julian) float64 {

	Y := FractionalYear(jd)
	gmlSun := GeometricMeanLongitudeSun(jd)
	gmaSun := GeometricMeanAnomalySun(jd)
	eccEO := EccentricityEarthOrbit(jd)

	return angle.Radians(Y*(2*gmlSun).Sin() -
		2*eccEO*gmaSun.Sin() +
		4*Y*eccEO*gmaSun.Sin()*(2*gmlSun).Cos() -
		0.5*Y*Y*(4*gmlSun).Sin() -
		1.25*eccEO*eccEO*(2*gmaSun).Sin()).Minutes()
}

func LocalSolarTime(loc GeoLocation, jd julian.Julian, tz_offset int) SolarTime {

	lat := loc.Latitude
	lon := loc.Longitude
	eot := EquationOfTime(jd)
	sunDecl := SunDeclination(jd)

	solarNoon := (720 - lon.Minutes() - eot + float64(tz_offset*min_p_hr)) / min_p_day
	haSunrise := angle.Acos(angle.Degrees(90.833).Cos()/(lat.Cos()*sunDecl.Cos()) - lat.Tan()*sunDecl.Tan()).Minutes()

	return SolarTime{
		SolarNoon:        solarNoon,
		SunriseTime:      solarNoon - haSunrise/min_p_day,
		SunsetTime:       solarNoon + haSunrise/min_p_day,
		SunlightDuration: 2 * haSunrise,
	}
}

// trueSolarTime True Solar Time (min)
func TrueSolarTime(loc GeoLocation, jd julian.Julian) float64 {
	eot := EquationOfTime(jd)
	tod := jd.Time() + 0.5
	long := loc.Longitude

	return math.Mod(tod*min_p_day+eot+long.Minutes(), min_p_day)
}

// HourAngle calculates the Hour Angle (deg) from the true solar time (minutes)
func HourAngle(loc GeoLocation, jd julian.Julian) angle.Angle {
	tst := TrueSolarTime(loc, jd)
	deg := angle.Minutes(tst)

	if tst < 0 {
		return deg + angle.Degrees(180)
	}
	return deg - angle.Degrees(180)
}

// SolarZenithAngle Solar Zenith Angle (deg)
func SolarZenithAngle(loc GeoLocation, jd julian.Julian) angle.Angle {
	ha := HourAngle(loc, jd)
	sunDecl := SunDeclination(jd)
	lat := loc.Latitude

	return angle.Acos(lat.Sin()*sunDecl.Sin() + lat.Cos()*sunDecl.Cos()*ha.Cos())
}

// SolarElevationAngle Solar Elevation Angle (deg)
func SolarElevationAngle(loc GeoLocation, jd julian.Julian) angle.Angle {
	return angle.Degrees(90) - SolarZenithAngle(loc, jd)
}

func ApproxAtmosphericRefraction(loc GeoLocation, jd julian.Julian) angle.Angle {

	seAngle := SolarElevationAngle(loc, jd)
	switch {
	case seAngle > angle.Degrees(85):
		return 0
	case seAngle > angle.Degrees(5):
		return angle.Degrees(58.1/seAngle.Tan()-0.07/math.Pow(seAngle.Tan(), 3)+0.000086/math.Pow(seAngle.Tan(), 5)) / 3600
	case seAngle > angle.Degrees(-0.575):
		return (1735 + seAngle*(-518.2+seAngle*(103.4+seAngle*(-12.79+seAngle*0.711)))) / 3600
	default:
		return angle.Degrees(-20.772/seAngle.Tan()) / 3600
	}
}

// SolarElevationCorrected Solar Elevation corrected for atm refraction (deg)
func SolarElevationCorrected(loc GeoLocation, jd julian.Julian) angle.Angle {
	seAngle := SolarElevationAngle(loc, jd)
	approxAtRef := ApproxAtmosphericRefraction(loc, jd)

	return seAngle + approxAtRef
}

// solarAzimuthAngle Solar Azimuth Angle (deg cw from N)
func SolarAzimuthAngle(loc GeoLocation, jd julian.Julian) angle.Angle {

	lat := loc.Latitude
	ha := HourAngle(loc, jd)
	solarZA := SolarZenithAngle(loc, jd)
	sunDecl := SunDeclination(jd)

	az := angle.Acos((lat.Sin()*solarZA.Cos() - sunDecl.Sin()) / (lat.Cos() * solarZA.Sin())).Degrees()
	if ha > 0 {
		az = az + 180
	} else {
		az = 540 - az
	}
	return angle.Degrees(az).Mod()
}
