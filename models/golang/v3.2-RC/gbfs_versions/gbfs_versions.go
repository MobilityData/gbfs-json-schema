// Copyright 2025 MobilityData
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Code generated from JSON Schema using quicktype. DO NOT EDIT.
// To parse and unparse this JSON data, add this code to your project and do:
//
//    gbfsVersions, err := UnmarshalGbfsVersions(bytes)
//    bytes, err = gbfsVersions.Marshal()

package gbfs_versions



import "encoding/json"

func UnmarshalGbfsVersions(data []byte) (GbfsVersions, error) {
	var r GbfsVersions
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *GbfsVersions) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

// Lists all feed endpoints published according to version sof the GBFS documentation.
// (added in v1.1)
type GbfsVersions struct {
	// Response data in the form of name:value pairs.                                                       
	Data                                                                                        Data        `json:"data"`
	// Last time the data in the feed was updated in RFC3339 format.                                        
	LastUpdated                                                                                 string   `json:"last_updated"`
	// Number of seconds before the data in the feed will be updated again (0 if the data should            
	// always be refreshed).                                                                                
	TTL                                                                                         int64       `json:"ttl"`
	// GBFS version number to which the feed conforms, according to the versioning framework.               
	Version                                                                                     VersionEnum `json:"version"`
}

// Response data in the form of name:value pairs.
type Data struct {
	// Contains one object, as defined below, for each of the available versions of a feed. The                 
	// array must be sorted by increasing MAJOR and MINOR version number.                                       
	Versions                                                                                   []VersionElement `json:"versions"`
}

type VersionElement struct {
	// URL of the corresponding gbfs.json endpoint            
	URL                                                string `json:"url"`
	// The semantic version of the feed in the form X.Y       
	Version                                            string `json:"version"`
}

type VersionEnum string

const (
	The32RC VersionEnum = "3.2-RC"
)
