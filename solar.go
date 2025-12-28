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

type Location struct {
	Latitude  angle.Angle
	Longitude angle.Angle
	// JD             julian.Date
	TimeZoneOffset time.Duration
}

func dayDuration(day float64) time.Duration {
	return time.Duration(day * day_ns)
}

// GeometricMeanLongitudeSun calculates the Geometric Mean Longitude of the Sun (deg)
//
// Note: The geometric mean longitude of the sun is an angular measurement
// that represents the average position of the sun along the ecliptic plane,
// assuming a circular orbit for simplification.
func GeometricMeanLongitudeSun(jd julian.Date) angle.Angle {
	jc := jd.Century()

	return angle.Degrees(280.46646 + (36000.76983+0.0003032*jc)*jc).Mod()
}

// GeometricMeanAnomalySun calculates the Geometric Mean Anomaly of the Sun (deg)
//
// Note: The geometric mean anomaly of the sun is an angular measurement
// that represents the position of the sun in its elliptical orbit around the Earth,
// assuming a circular orbit for simplification.
func GeometricMeanAnomalySun(jd julian.Date) angle.Angle {
	jc := jd.Century()

	return angle.Degrees(357.52911 + (35999.05029-0.0001537*jc)*jc)
}

// EccentricityEarthOrbit calculates the Eccentricity of Earth Orbit
//
// Note: The eccentricity of Earth's orbit is a measure of how much the orbit deviates from a perfect circle.
// It affects the distance between the Earth and the Sun throughout the year, influencing seasonal variations.
func EccentricityEarthOrbit(jd julian.Date) float64 {
	jc := jd.Century()

	return 0.016708634 - (0.000042037+0.0000001267*jc)*jc
}

// SunEquationOfCenter calculates the Sun's Equation of Center (deg)
//
// Note: The equation of center is the angular difference between the true anomaly
// and the mean anomaly of the sun, accounting for the elliptical shape of Earth's orbit.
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

// SunTrueLongitude calculate the Sun's True Longitude (deg)
//
// Note: The true longitude of the sun is the angle between the vernal equinox
// and the sun's actual position in its orbit around the Earth, measured along the ecliptic plane.
func SunTrueLongitude(jd julian.Date) angle.Angle {
	sunEOC := SunEquationOfCenter(jd)
	gmlSun := GeometricMeanLongitudeSun(jd)

	return gmlSun + angle.Degrees(sunEOC)
}

// SunTrueAnomaly calculate the Sun's True Anomaly (deg)
//
// Note: The true anomaly of the sun is the angle between the direction of perihelion
// and the current position of the sun as seen from Earth, measured at the focus of the elliptical orbit.
func SunTrueAnomaly(jd julian.Date) angle.Angle {
	sunEOC := SunEquationOfCenter(jd)
	gmaSun := GeometricMeanAnomalySun(jd)

	return gmaSun + angle.Degrees(sunEOC)
}

// SunRadiusVector calculate the Sun's Radius Vector (AU)
//
// Note: The Sun's radius vector is the distance between the Earth and the Sun,
// measured in Astronomical Units (AUs). It varies throughout the year due to the elliptical shape of Earth's orbit.
func SunRadiusVector(jd julian.Date) float64 {
	stAnomaly := SunTrueAnomaly(jd)
	eeo := EccentricityEarthOrbit(jd)

	return (1.000001018 * (1 - eeo*eeo)) / (1 + eeo*stAnomaly.Cos())
}

// SunApparentLongitude calculate the Sun's Apparent Longitude (deg)
//
// Note: The apparent longitude of the sun is the angle between the vernal equinox
// and the sun's position in the sky, as observed from Earth, accounting for
// the effects of nutation and aberration.
func SunApparentLongitude(jd julian.Date) angle.Angle {
	jc := jd.Century()
	sunTL := SunTrueLongitude(jd)

	return angle.Degrees(sunTL.Degrees() - 0.00569 - 0.00478*angle.Degrees(125.04-1934.136*jc).Sin())
}

// MeanObliqueEcliptic calculate the Mean Obliquity of the Ecliptic (deg)
//
// Note: The mean obliquity of the ecliptic is the average angle between the Earth's equatorial plane
// and the plane of the ecliptic, which is the apparent path of the sun across the sky over the course of a year.
func MeanObliqueEcliptic(jd julian.Date) angle.Angle {
	jc := jd.Century()

	return angle.Degrees(23 + (26+(21.448-jc*(46.815+jc*(0.00059-jc*0.001813)))/60)/60)
}

// ObliqueCorr calculate the Obliquity Correction (deg)
//
// Note: The obliquity correction accounts for the slight variations in the Earth's axial tilt
// over time, which affects the apparent position of the sun in the sky.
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

// SunDeclination calculates the Sun's Declination (deg)
//
// Note: The declination of the sun is the angle between the rays of the sun and the plane of the Earth's equator.
func SunDeclination(jd julian.Date) angle.Angle {
	oc := ObliqueCorr(jd)
	sunAL := SunApparentLongitude(jd)

	return angle.Asin(oc.Sin() * sunAL.Sin())
}

// FractionalYear Fractional Year
//
// Note: The fractional year is used in the calculation of the Equation of Time
// and represents the position of the Earth in its orbit around the Sun,
// normalized to a range from 0 to 1 over the course of a year.
func FractionalYear(jd julian.Date) float64 {
	oc := ObliqueCorr(jd)
	x := (oc / 2).Tan()
	return x * x
}

// EquationOfTime the Equation of Time (EoT) calculation computes the difference between
// apparent solar time and mean solar time.
//
// Note: The Equation of Time accounts for the eccentricity of Earth's orbit
// and the axial tilt of the Earth, which cause variations in the solar time throughout the year.
// The result is given as a time.Duration, representing the time difference.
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

// solarNoon calculates the solar noon time as time.Duration
// for the given location and julian date, adjusted for the provided timezone offset.
func (loc Location) solarNoon(jd julian.Date) time.Duration {
	return 12*time.Hour - loc.Longitude.Duration() - EquationOfTime(jd) + loc.TimeZoneOffset
}

// sunriseHourAngle calculates the hour angle at sunrise as time.Duration
// for the given location and julian date.
//
// Note: The hour angle at sunrise is the angular distance the Earth must rotate
// for the sun to reach the horizon, which is used to calculate sunrise and sunset times.
func (loc Location) sunriseHourAngle(jd julian.Date) angle.Angle {
	lat := loc.Latitude
	sunDecl := SunDeclination(jd)
	return angle.Acos(angle.Degrees(90.833).Cos()/(lat.Cos()*sunDecl.Cos()) - lat.Tan()*sunDecl.Tan())
}

// SunTimes calculates the solar time (sunrise and sunset) for the given
// location and julian date, adjusted for the provided timezone offset.
//
// Note: The timezone offset should be provided as a time.Duration representing
// the difference from UTC (e.g., for UTC+2, use 2*time.Hour).
func (loc Location) SunTimes(jd julian.Date) (time.Duration, time.Duration) {

	solarNoon := loc.solarNoon(jd)
	haSunrise := loc.sunriseHourAngle(jd)
	timeOffset := haSunrise.Duration()

	return solarNoon - timeOffset, solarNoon + timeOffset
}

// TrueSolarTime calculates the True Solar Time (TST) from the local solar time (duration since midnight)
//
// Note: True Solar Time is the time based on the actual position of the sun in the sky,
// which can differ from standard clock time due to the equation of time and the observer's longitude.
func (loc Location) TrueSolarTime(jd julian.Date) time.Duration {
	eot := EquationOfTime(jd)
	tod := dayDuration(jd.Time() + 0.5)

	return tod + eot + loc.Longitude.Duration()
}

// HourAngle calculates the Hour Angle (deg) from the true solar time
//
// Note: Hour angle is the measure of time since solar noon, expressed in angular measurement (degrees).
func (loc Location) HourAngle(jd julian.Date) angle.Angle {
	tst := loc.TrueSolarTime(jd)
	deg := angle.Minutes(tst.Minutes())

	if tst < 0 {
		return deg + angle.Degrees(180)
	}
	return deg - angle.Degrees(180)
}

// SolarZenith calculates the Solar Zenith Angle
//
// Note: Zenith angle is the angle between the vertical and the line to the sun.
func (loc Location) SolarZenith(jd julian.Date) angle.Angle {
	ha := loc.HourAngle(jd)
	sunDecl := SunDeclination(jd)
	lat := loc.Latitude

	return angle.Acos(lat.Sin()*sunDecl.Sin() + lat.Cos()*sunDecl.Cos()*ha.Cos())
}

// SolarElevation calculates the Solar Elevation Angle
//
// Note: Elevation angle is the angle between the horizon and the line to the sun.
func (loc Location) SolarElevation(jd julian.Date) angle.Angle {
	return angle.Degrees(90) - loc.SolarZenith(jd)
}

// ApproxAtmosphericRefraction Approx Atmospheric Refraction (deg)
//
// This function estimates the atmospheric refraction based on the solar elevation angle.
// The refraction is given in degrees and is added to the solar elevation angle
// to correct for the bending of light as it passes through the Earth's atmosphere.
// The approximation is based on standard atmospheric conditions.
func (loc Location) ApproxAtmosphericRefraction(jd julian.Date) angle.Angle {
	const sec_deg = 3600

	se := loc.SolarElevation(jd)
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

// SolarElevationCorrected calculates the Solar Elevation Angle corrected for atmospheric refraction
//
// Note: This function adjusts the solar elevation angle by adding an approximation
// of atmospheric refraction, providing a more accurate representation of the sun's position
// as observed from the Earth's surface.
func (loc Location) SolarElevationCorrected(jd julian.Date) angle.Angle {
	seAngle := loc.SolarElevation(jd)
	approxAtRef := loc.ApproxAtmosphericRefraction(jd)

	return seAngle + approxAtRef
}

// SolarAzimuth Solar Azimuth Angle (deg cw from N)
//
// Note: Azimuth angle is calculated from north (0 degrees) clockwise to south (180 degrees)
// and back to north (360 degrees).
func (loc Location) SolarAzimuth(jd julian.Date) angle.Angle {

	latitude := loc.Latitude
	ha := loc.HourAngle(jd)
	zenith := loc.SolarZenith(jd)
	declination := SunDeclination(jd)

	azimuth := angle.Acos((latitude.Sin()*zenith.Cos() - declination.Sin()) / (latitude.Cos() * zenith.Sin())).Degrees()
	if ha > 0 {
		azimuth = azimuth + 180
	} else {
		azimuth = 540 - azimuth
	}
	return angle.Degrees(azimuth).Mod()
}
