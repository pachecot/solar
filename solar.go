// Package solar provides functions to calculate solar position and related parameters
// based on geographic location and time.
//
// It includes calculations for solar time, solar elevation, azimuth, sunrise, and sunset times.
// The calculations are based on standard astronomical algorithms.
//
// References:
// - https://gml.noaa.gov/grad/solcalc/calcdetails.html
package solar

import (
	"math"
	"time"

	"github.com/pachecot/angle"
	"github.com/pachecot/julian"
)

const (
	day_h  = 24
	day_m  = day_h * 60
	day_s  = day_m * 60
	day_ns = day_s * 1_000_000_000
)

// SolarTime
type SolarTime struct {

	// Sunrise Time from midnight
	Sunrise time.Duration

	// Sunset Time from midnight
	Sunset time.Duration
}

type GeoLocation struct {
	Latitude  angle.Angle
	Longitude angle.Angle
}

type LocalTime struct {
	GeoLocation
	JD julian.Date
}

func dayDuration(day float64) time.Duration {
	return time.Duration(day * day_ns)
}

// GeometricMeanLongitudeSun Geom Mean Longitude Sun (deg)
func GeometricMeanLongitudeSun(jd julian.Date) angle.Angle {
	jc := jd.Century()

	return angle.Degrees(280.46646 + (36000.76983+0.0003032*jc)*jc).Mod()
}

// GeometricMeanAnomalySun Geom Mean Anomaly Sun (deg)
func GeometricMeanAnomalySun(jd julian.Date) angle.Angle {
	jc := jd.Century()

	return angle.Degrees(357.52911 + (35999.05029-0.0001537*jc)*jc)
}

// EccentricityEarthOrbit Eccentricity Earth Orbit
func EccentricityEarthOrbit(jd julian.Date) float64 {
	jc := jd.Century()

	return 0.016708634 - (0.000042037+0.0000001267*jc)*jc
}

// SunEquationOfCenter Sun Eq of Center
func SunEquationOfCenter(jd julian.Date) float64 {
	gmaSun := GeometricMeanAnomalySun(jd)
	jc := jd.Century()

	return gmaSun.Sin()*
		(1.914602-(0.004817+0.000014*jc)*jc) +
		(2*gmaSun).Sin()*
			(0.019993-0.000101*jc) +
		(3*gmaSun).Sin()*
			0.000289
}

// SunTrueLongitude Sun True Long (deg)
func SunTrueLongitude(jd julian.Date) angle.Angle {
	sunEOC := SunEquationOfCenter(jd)
	gmlSun := GeometricMeanLongitudeSun(jd)

	return gmlSun + angle.Degrees(sunEOC)
}

// SunTrueAnomaly Sun True Anomaly (deg)
func SunTrueAnomaly(jd julian.Date) angle.Angle {
	sunEOC := SunEquationOfCenter(jd)
	gmaSun := GeometricMeanAnomalySun(jd)

	return gmaSun + angle.Degrees(sunEOC)
}

// SunRadiusVector Sun Radius Vector (AUs)
func SunRadiusVector(jd julian.Date) float64 {
	stAnomaly := SunTrueAnomaly(jd)
	eeo := EccentricityEarthOrbit(jd)

	return (1.000001018 * (1 - eeo*eeo)) / (1 + eeo*stAnomaly.Cos())
}

// SunApparentLongitude Sun Apparent Longitude (deg)
func SunApparentLongitude(jd julian.Date) angle.Angle {
	jc := jd.Century()
	sunTL := SunTrueLongitude(jd)

	return angle.Degrees(sunTL.Degrees() - 0.00569 - 0.00478*angle.Degrees(125.04-1934.136*jc).Sin())
}

// MeanObliqueEcliptic Mean Oblique Ecliptic (deg)
func MeanObliqueEcliptic(jd julian.Date) angle.Angle {
	jc := jd.Century()

	return angle.Degrees(23 + (26+(21.448-jc*(46.815+jc*(0.00059-jc*0.001813)))/60)/60)
}

// ObliqueCorr Oblique Corr (deg)
func ObliqueCorr(jd julian.Date) angle.Angle {
	jc := jd.Century()
	moe := MeanObliqueEcliptic(jd)

	return moe + angle.Degrees(0.00256*angle.Degrees(125.04-1934.136*jc).Cos())
}

// SunRightAscension Sun Right Ascension (deg)
func SunRightAscension(jd julian.Date) angle.Angle {
	oc := ObliqueCorr(jd)
	sunAL := SunApparentLongitude(jd)

	return angle.Atan2(oc.Cos()*sunAL.Sin(), sunAL.Cos())
}

// sunDeclination Sun Declination (deg)
func SunDeclination(jd julian.Date) angle.Angle {
	oc := ObliqueCorr(jd)
	sunAL := SunApparentLongitude(jd)

	return angle.Asin(oc.Sin() * sunAL.Sin())
}

// FractionalYear Fractional Year
func FractionalYear(jd julian.Date) float64 {
	oc := ObliqueCorr(jd)
	x := (oc / 2).Tan()
	return x * x
}

// EquationOfTime the Equation of Time (EoT) calculation computes the difference between
// apparent solar time and mean solar time.
func EquationOfTime(jd julian.Date) time.Duration {

	Y := FractionalYear(jd)
	gmlSun := GeometricMeanLongitudeSun(jd)
	gmaSun := GeometricMeanAnomalySun(jd)
	eccEO := EccentricityEarthOrbit(jd)

	return angle.Radians(Y*(2*gmlSun).Sin() -
		2*eccEO*gmaSun.Sin() +
		4*Y*eccEO*gmaSun.Sin()*(2*gmlSun).Cos() -
		0.5*Y*Y*(4*gmlSun).Sin() -
		1.25*eccEO*eccEO*(2*gmaSun).Sin()).Duration()
}

func (lt LocalTime) localSolarNoon(tz_offset time.Duration) time.Duration {
	return 12*time.Hour - lt.Longitude.Duration() - EquationOfTime(lt.JD) + tz_offset
}

// localHaSunrise calculates the hour angle at sunrise as time.Duration
// for the given location and julian date.
func (lt LocalTime) localHaSunrise() time.Duration {
	lat := lt.Latitude
	sunDecl := SunDeclination(lt.JD)
	return angle.Acos(angle.Degrees(90.833).Cos()/(lat.Cos()*sunDecl.Cos()) - lat.Tan()*sunDecl.Tan()).Duration()
}

func (lt LocalTime) SolarTime(tz_offset time.Duration) SolarTime {

	solarNoon := lt.localSolarNoon(tz_offset)
	haSunrise := lt.localHaSunrise()

	return SolarTime{
		Sunrise: solarNoon - haSunrise,
		Sunset:  solarNoon + haSunrise,
	}
}

// TrueSolarTime calculates the True Solar Time (TST) from the local solar time (duration since midnight)
func (lt LocalTime) TrueSolarTime() time.Duration {
	eot := EquationOfTime(lt.JD)
	tod := dayDuration(lt.JD.Time() + 0.5)

	return tod + eot + lt.Longitude.Duration()
}

// HourAngle calculates the Hour Angle (deg) from the true solar time
func (lt LocalTime) HourAngle() angle.Angle {
	tst := lt.TrueSolarTime()
	deg := angle.Minutes(tst.Minutes())

	if tst < 0 {
		return deg + angle.Degrees(180)
	}
	return deg - angle.Degrees(180)
}

// SolarZenithAngle Solar Zenith Angle (deg)
func (lt LocalTime) SolarZenithAngle() angle.Angle {
	ha := lt.HourAngle()
	sunDecl := SunDeclination(lt.JD)
	lat := lt.Latitude

	return angle.Acos(lat.Sin()*sunDecl.Sin() + lat.Cos()*sunDecl.Cos()*ha.Cos())
}

// SolarElevationAngle Solar Elevation Angle (deg)
func (lt LocalTime) SolarElevationAngle() angle.Angle {
	return angle.Degrees(90) - lt.SolarZenithAngle()
}

// ApproxAtmosphericRefraction Approx Atmospheric Refraction (deg)
func (lt LocalTime) ApproxAtmosphericRefraction() angle.Angle {
	const sec_deg = 3600

	se := lt.SolarElevationAngle()
	switch {
	case se > angle.Degrees(85):
		return 0
	case se > angle.Degrees(5):
		return angle.Degrees((58.1/se.Tan() -
			0.07/math.Pow(se.Tan(), 3) +
			0.000086/math.Pow(se.Tan(), 5)) /
			sec_deg)
	case se > angle.Degrees(-0.575):
		h := se.Degrees()
		return angle.Degrees((1735 + h*(-518.2+h*(103.4+h*(-12.79+h*0.711)))) / sec_deg)
	default:
		return angle.Degrees((-20.772 / se.Tan()) / sec_deg)
	}
}

// SolarElevationCorrected Solar Elevation corrected for atm refraction (deg)
func (lt LocalTime) SolarElevationCorrected() angle.Angle {
	seAngle := lt.SolarElevationAngle()
	approxAtRef := lt.ApproxAtmosphericRefraction()

	return seAngle + approxAtRef
}

// SolarAzimuthAngle Solar Azimuth Angle (deg cw from N)
//
// Note: Azimuth angle is calculated from north (0 degrees) clockwise to south (180 degrees)
// and back to north (360 degrees).
func (lt LocalTime) SolarAzimuthAngle() angle.Angle {

	lat := lt.Latitude
	ha := lt.HourAngle()
	solarZA := lt.SolarZenithAngle()
	sunDecl := SunDeclination(lt.JD)

	az := angle.Acos((lat.Sin()*solarZA.Cos() - sunDecl.Sin()) / (lat.Cos() * solarZA.Sin())).Degrees()
	if ha > 0 {
		az = az + 180
	} else {
		az = 540 - az
	}
	return angle.Degrees(az).Mod()
}
