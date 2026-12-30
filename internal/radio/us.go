package radio

import (
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// US returns the United States and its rules. Only this file knows about states, call signs, and AM
// and FM frequencies.
func US() Country {
	return Country{
		Code:       "US",
		Name:       "United States",
		Regions:    usStates,
		region:     usState,
		isLocal:    usIsLocal,
		identities: usIdentities,
	}
}

// usStates are the 50 states and the District of Columbia, by name.
var usStates = []Region{
	{"US-AL", "Alabama"},
	{"US-AK", "Alaska"},
	{"US-AZ", "Arizona"},
	{"US-AR", "Arkansas"},
	{"US-CA", "California"},
	{"US-CO", "Colorado"},
	{"US-CT", "Connecticut"},
	{"US-DE", "Delaware"},
	{"US-DC", "District of Columbia"},
	{"US-FL", "Florida"},
	{"US-GA", "Georgia"},
	{"US-HI", "Hawaii"},
	{"US-ID", "Idaho"},
	{"US-IL", "Illinois"},
	{"US-IN", "Indiana"},
	{"US-IA", "Iowa"},
	{"US-KS", "Kansas"},
	{"US-KY", "Kentucky"},
	{"US-LA", "Louisiana"},
	{"US-ME", "Maine"},
	{"US-MD", "Maryland"},
	{"US-MA", "Massachusetts"},
	{"US-MI", "Michigan"},
	{"US-MN", "Minnesota"},
	{"US-MS", "Mississippi"},
	{"US-MO", "Missouri"},
	{"US-MT", "Montana"},
	{"US-NE", "Nebraska"},
	{"US-NV", "Nevada"},
	{"US-NH", "New Hampshire"},
	{"US-NJ", "New Jersey"},
	{"US-NM", "New Mexico"},
	{"US-NY", "New York"},
	{"US-NC", "North Carolina"},
	{"US-ND", "North Dakota"},
	{"US-OH", "Ohio"},
	{"US-OK", "Oklahoma"},
	{"US-OR", "Oregon"},
	{"US-PA", "Pennsylvania"},
	{"US-RI", "Rhode Island"},
	{"US-SC", "South Carolina"},
	{"US-SD", "South Dakota"},
	{"US-TN", "Tennessee"},
	{"US-TX", "Texas"},
	{"US-UT", "Utah"},
	{"US-VT", "Vermont"},
	{"US-VA", "Virginia"},
	{"US-WA", "Washington"},
	{"US-WV", "West Virginia"},
	{"US-WI", "Wisconsin"},
	{"US-WY", "Wyoming"},
}

func usState(station DirectoryStation) (string, bool) {
	name := strings.TrimSpace(station.State)
	for _, state := range usStates {
		if strings.EqualFold(state.Name, name) {
			return state.Code, true
		}
	}
	return "", false
}

// Companies that rent a stream to anyone. AM and FM stations use them too, but most of what they carry
// is web-only, and often has a made-up frequency or call sign in its name.
var usRentedHosts = []string{
	"asurahosting.com", "caster.fm", "citrus3.com", "fastcast4u.com", "live365.com", "myradiostream.com",
	"radio.co", "radioboss.fm", "radioca.st", "radioking.com", "rcast.net", "shoutca.st",
	"torontocast.com", "voscast.com", "zeno.fm", "zenolive.com",
}

// usIsLocal looks for signs of an AM or FM station: a call sign, in the name or the address, or a
// frequency in the name. On a rented host it takes both, or a call sign with its band, as in KPTL-LP.
func usIsLocal(station DirectoryStation) (bool, string) {
	sign := usFindCallSign(station)
	call, frequency := sign.call, usFrequency(station.Name)

	switch {
	case usOnRentedHost(station) && !sign.hasBand && (call == "" || frequency == ""):
		return false, "on a host that anyone can rent, without both a call sign and a frequency"
	case call != "" && frequency != "":
		return true, "call sign " + call + ", frequency " + frequency
	case call != "":
		return true, "call sign " + call
	case frequency != "":
		return true, "frequency " + frequency
	default:
		return false, "no call sign or frequency"
	}
}

func usOnRentedHost(station DirectoryStation) bool {
	stream, err := url.Parse(station.streamURL())
	if err != nil {
		return false
	}
	host := strings.ToLower(stream.Hostname())
	return strings.Contains(host, "live365") || slices.ContainsFunc(usRentedHosts, func(rented string) bool {
		return host == rented || strings.HasSuffix(host, "."+rented)
	})
}

// A call sign is a station's official name: K or W, then two or three letters. Some write K-UTE.
var (
	usNameCallSign = regexp.MustCompile(`\b([KW])-?([A-Z]{2,3})\b(-?(?:FM|AM|LP)\b)?`)

	// The last part of an address, such as KSUB, KPCWFM_SC or townsquare-kdxufmhd2aac-hlsc3.m3u8.
	// In lower case it could be any word, so it needs the band after it.
	usUpperMount = regexp.MustCompile(`^([KW][A-Z]{2,3}?)(?:FM|AM)?(?:HD\d)?(?:AAC|MP3)?\d*(?:_[A-Z0-9_]+)?$`)
	usLowerMount = regexp.MustCompile(`(?:^|[-_])([kw][a-z]{2,3})(?:fm|am)(?:hd\d)?(?:aac|mp3)?\d*(?:[-_.]|$)`)
)

// Words in capitals that look like a call sign. Some are real ones too, so they count when the band
// follows, as in KIND-LP.
var usNotCallSigns = []string{
	"KEY", "KICK", "KID", "KIDS", "KIND", "KING", "KISS", "KOOL", "KPOP", "WAR", "WAVE", "WAY", "WEB",
	"WEST", "WHAT", "WHEN", "WILD", "WIN", "WIND", "WINE", "WITH", "WOLF", "WORD", "WORK", "WOW",
}

// usCallSign is a call sign, and what was found with it.
type usCallSign struct {
	call    string // empty when there is none
	hasBand bool   // the name has the band after it, as in KIND-LP
	channel string // the number of its HD channel, or empty for the main one
}

// usFindCallSign looks in a station's name and then in its address. The HD channel comes from the same
// place as the call sign, so two stations that both look like "KCBX" to a listener count as one, even
// when an address shows that one of them is HD2.
func usFindCallSign(station DirectoryStation) usCallSign {
	for _, match := range usNameCallSign.FindAllStringSubmatch(station.Name, -1) {
		call, hasBand := match[1]+match[2], match[3] != ""
		if hasBand || !slices.Contains(usNotCallSigns, call) {
			return usCallSign{call: call, hasBand: hasBand, channel: usHDChannel(station.Name)}
		}
	}

	stream, err := url.Parse(station.streamURL())
	if err != nil {
		return usCallSign{}
	}
	for part := range strings.SplitSeq(stream.Path, "/") {
		match := usUpperMount.FindStringSubmatch(part)
		if match == nil {
			match = usLowerMount.FindStringSubmatch(part)
		}
		if match == nil {
			continue
		}
		if call := strings.ToUpper(match[1]); !slices.Contains(usNotCallSigns, call) {
			return usCallSign{call: call, channel: usHDChannel(part)}
		}
	}
	return usCallSign{}
}

var usHD = regexp.MustCompile(`(?i)HD-?([2-9])`)

// usHDChannel returns the number of the HD channel in a text. HD1 is the main one, so it doesn't count.
func usHDChannel(text string) string {
	if match := usHD.FindStringSubmatch(text); match != nil {
		return match[1]
	}
	return ""
}

var (
	usDecimal  = regexp.MustCompile(`(?:^|[^\d.])(\d{2,3}\.\d)(?:$|[^\d])`)
	usWholeFM  = regexp.MustCompile(`(?i)\bFM ?(\d{2,3})\b|\b(\d{2,3}) ?FM\b`)
	usLetterFM = regexp.MustCompile(`\b[A-Z](\d{2,3})\b`) // X96
	usWholeAM  = regexp.MustCompile(`(?i)\bAM ?(\d{3,4})\b|\b(\d{3,4}) ?AM\b`)
	usBareAM   = regexp.MustCompile(`(?:^|\s)(\d{3,4})(?:$|\s)`) // ESPN 700
)

// usFrequency returns the first AM or FM frequency in a name, or "" when there is none.
func usFrequency(name string) string {
	for _, match := range usDecimal.FindAllStringSubmatch(name, -1) {
		if isUSFM(match[1]) {
			return match[1]
		}
	}
	for _, pattern := range []*regexp.Regexp{usWholeFM, usLetterFM} {
		for _, match := range pattern.FindAllStringSubmatch(name, -1) {
			// Stations round theirs: X96 is on 96.3.
			if number := strings.Join(match[1:], ""); inRange(number, 88, 108) {
				return number
			}
		}
	}
	for _, pattern := range []*regexp.Regexp{usWholeAM, usBareAM} {
		for _, match := range pattern.FindAllStringSubmatch(name, -1) {
			number := strings.Join(match[1:], "")
			// On its own, 1000 is usually a count, as in "1000 Christmas".
			if pattern == usBareAM && number == "1000" {
				continue
			}
			if inRange(number, 530, 1700) && strings.HasSuffix(number, "0") {
				return number
			}
		}
	}
	return ""
}

// isUSFM reports whether a number such as "101.5" is an FM frequency. In the US they go from 87.7 to
// 107.9, and always end in an odd digit.
func isUSFM(number string) bool {
	value, err := strconv.ParseFloat(number, 64)
	return err == nil && value >= 87.7 && value <= 107.9 && strings.ContainsAny(number[len(number)-1:], "13579")
}

func inRange(number string, low, high int) bool {
	value, err := strconv.Atoi(number)
	return err == nil && value >= low && value <= high
}

// Hosts that give the same station several addresses, one for each format or quality, with a number
// that stays the same.
var usStationNumbers = []struct {
	host   string
	number *regexp.Regexp
}{
	{"cdnstream.com", regexp.MustCompile(`^/(\d+)_`)},
	{"cdnstream1.com", regexp.MustCompile(`^/(\d+)_`)},
	{"streamon.fm", regexp.MustCompile(`^/(\d+)_`)},
	{"ihrhls.com", regexp.MustCompile(`^/(zc\d+)\b`)},
	{"live365.com", regexp.MustCompile(`^/([ab]\d+(?:_\d)?)(?:/|$)`)},
}

// usIdentities returns a station's call sign, and its number on a host that gives one. A call sign has
// up to four HD channels, extra stations inside the same signal, and each counts as its own.
func usIdentities(station DirectoryStation) []string {
	var identities []string
	if sign := usFindCallSign(station); sign.call != "" {
		identities = append(identities, "call sign "+sign.call+" "+sign.channel)
	}

	stream, err := url.Parse(station.streamURL())
	if err != nil {
		return identities
	}
	for _, known := range usStationNumbers {
		if !strings.HasSuffix(strings.ToLower(stream.Hostname()), "."+known.host) {
			continue
		}
		if match := known.number.FindStringSubmatch(stream.Path); match != nil {
			// cdnstream.com and cdnstream1.com are one company, with the same numbers.
			host := strings.Replace(known.host, "cdnstream1", "cdnstream", 1)
			identities = append(identities, "station "+host+" "+match[1])
		}
	}
	return identities
}
