package vprinter

// Copyright 2022 Matthew R. Wilson <mwilson@mattwilson.org>
//
// This file is part of virtual1403
// <https://github.com/racingmars/virtual1403>.
//
// virtual1403 is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// virtual1403 is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with virtual1403. If not, see <https://www.gnu.org/licenses/>.

import (
	_ "embed"
	"strings"
)

var DarkGreen = ColorRGB{99, 182, 99}
var LightGreen = ColorRGB{219, 240, 219}

var DarkBlue = ColorRGB{65, 182, 255}
var LightBlue = ColorRGB{214, 239, 255}

//go:embed IBMPlexMono-Regular.ttf
var defaultFont []byte

//go:embed IBM140310Pitch-Regular-MRW.ttf
var wornFont []byte

type ColorRGB struct{ R, G, B int }

type Profile struct {
	font       []byte
	fontSize   float64
	skipLines  int
	forceUpper bool
	drawBG     bool
	dark       ColorRGB
	light      ColorRGB
	lpi        int
}

// VintageMono use font size 11.4; worn use 10
func MakeProfileFromParameters(font []byte, fontsize float64, skipLines int, forceUpper,
	drawBG bool, dark ColorRGB, light ColorRGB) (*Profile, error) {
	p := &Profile{
		font:       font,
		fontSize:   fontsize,
		skipLines:  skipLines,
		forceUpper: forceUpper,
		drawBG:     drawBG,
		dark:       dark,
		light:      light,
		lpi:        6,
	}
	return p, nil
}

func MakeProfileFromName(profileName string, fontOverride []byte,
	sizeOverride float64) (*Profile, error) {

	// Some profiles use the proprietary 1403 Vintage Mono font that we can't
	// ship with the code. If the installation doesn't have that font (or
	// another font which the configuration provides), we use IBM Plex Mono
	// instead.
	tempFont := defaultFont
	if fontOverride != nil {
		tempFont = fontOverride
	}
	tempSize := 11.4
	if sizeOverride > 0 {
		tempSize = sizeOverride
	}

	switch strings.ToLower(profileName) {
	case "default-green":
		return MakeProfileFromParameters(tempFont, tempSize, 5, true, true, DarkGreen, LightGreen)
	case "default-green-noskip":
		return MakeProfileFromParameters(tempFont, tempSize, 0, true, true, DarkGreen, LightGreen)
	case "default-blue":
		return MakeProfileFromParameters(tempFont, tempSize, 5, true, true, DarkBlue, LightBlue)
	case "default-blue-noskip":
		return MakeProfileFromParameters(tempFont, tempSize, 0, true, true, DarkBlue, LightBlue)
	case "default-plain":
		return MakeProfileFromParameters(tempFont, tempSize, 5, true, false, ColorRGB{}, ColorRGB{})
	case "default-plain-noskip":
		return MakeProfileFromParameters(tempFont, tempSize, 0, true, false, ColorRGB{}, ColorRGB{})
	case "custom-green":
		return MakeProfileFromParameters(tempFont, tempSize, 5, false, true, DarkGreen, LightGreen)
	case "custom-green-noskip":
		return MakeProfileFromParameters(tempFont, tempSize, 0, false, true, DarkGreen, LightGreen)
	case "custom-blue":
		return MakeProfileFromParameters(tempFont, tempSize, 5, false, true, DarkBlue, LightBlue)
	case "custom-blue-noskip":
		return MakeProfileFromParameters(tempFont, tempSize, 0, false, true, DarkBlue, LightBlue)
	case "custom-plain":
		return MakeProfileFromParameters(tempFont, tempSize, 5, false, false, ColorRGB{}, ColorRGB{})
	case "custom-plain-noskip":
		return MakeProfileFromParameters(tempFont, tempSize, 0, false, false, ColorRGB{}, ColorRGB{})
	case "retro-green":
		return MakeProfileFromParameters(wornFont, 10, 5, true, true, DarkGreen, LightGreen)
	case "retro-green-noskip":
		return MakeProfileFromParameters(wornFont, 10, 0, true, true, DarkGreen, LightGreen)
	case "retro-blue":
		return MakeProfileFromParameters(wornFont, 10, 5, true, true, DarkBlue, LightBlue)
	case "retro-blue-noskip":
		return MakeProfileFromParameters(wornFont, 10, 0, true, true, DarkBlue, LightBlue)
	case "retro-plain":
		return MakeProfileFromParameters(wornFont, 10, 5, true, false, ColorRGB{}, ColorRGB{})
	case "retro-plain-noskip":
		return MakeProfileFromParameters(wornFont, 10, 0, true, false, ColorRGB{}, ColorRGB{})
	case "modern-green":
		return MakeProfileFromParameters(defaultFont, 11.4, 5, false, true, DarkGreen, LightGreen)
	case "modern-green-noskip":
		return MakeProfileFromParameters(defaultFont, 11.4, 0, false, true, DarkGreen, LightGreen)
	case "modern-blue":
		return MakeProfileFromParameters(defaultFont, 11.4, 5, false, true, DarkBlue, LightBlue)
	case "modern-blue-noskip":
		return MakeProfileFromParameters(defaultFont, 11.4, 0, false, true, DarkBlue, LightBlue)
	case "modern-plain":
		return MakeProfileFromParameters(defaultFont, 11.4, 5, false, false, ColorRGB{}, ColorRGB{})
	case "modern-plain-noskip":
		return MakeProfileFromParameters(defaultFont, 11.4, 0, false, false, ColorRGB{}, ColorRGB{})
	default:
		// default is the same as default-green
		return MakeProfileFromParameters(tempFont, tempSize, 5, true, true, DarkGreen, LightGreen)
	}
}

func SetLPI(profile *Profile, lpi int) {
	profile.lpi = lpi
}
