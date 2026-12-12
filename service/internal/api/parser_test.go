// Copyright 2024-2025 Diego Rodriguez Mancini
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package api

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRaValidation(t *testing.T) {
	testCases := map[string]float64{
		"":    -999,
		"aaa": -999,
		"-1":  -1,
		"0":   0,
		"1":   1,
		"360": 360,
		"5.5": 5.5,
	}

	for strRa, parsedRa := range testCases {
		result, _ := parseRa(strRa)
		require.Equal(t, result, parsedRa)
	}
}

func TestDecValidation(t *testing.T) {
	testCases := map[string]float64{
		"":    -999,
		"aaa": -999,
		"-1":  -1,
		"90":  90,
		"5.5": 5.5,
	}

	for strDec, expectedDec := range testCases {
		result, _ := parseDec(strDec)
		require.Equal(t, result, expectedDec)
	}
}

func TestRadiusValidation(t *testing.T) {
	testCases := map[string]float64{
		"":    -999,
		"aaa": -999,
		"-1":  -1,
		"0":   0,
		"1":   1,
		"5.5": 5.5,
	}

	for strRadius, parsedRadius := range testCases {
		result, _ := parseRadius(strRadius)
		require.Equal(t, result, parsedRadius)
	}
}

func TestNneighborValidation(t *testing.T) {
	testCases := map[string]int{
		"":    -999,
		"aaa": -999,
		"-1":  -1,
		"0":   0,
		"1":   1,
	}
	for testCase, expectedResult := range testCases {
		result, _ := parseNneighbor(testCase)
		require.Equal(t, expectedResult, result)
	}
}

func TestLightcurveCatalogValidation(t *testing.T) {
	testCases := map[string]string{
		"":          "all",
		"all":       "all",
		"ztf":       "ztf",
		"neowise":   "neowise",
		"allwise":   "neowise",
		"ALLWISE":   "neowise",
		" NeOWISE ": "neowise",
		"swift":     "swift",
		" SwIfT ":   "swift",
	}

	for catalog, expectedCatalog := range testCases {
		result, err := parseLightcurveCatalog(catalog)
		require.NoError(t, err)
		require.Equal(t, expectedCatalog, result)
	}

	_, err := parseLightcurveCatalog("gaia")
	require.Error(t, err)
}
