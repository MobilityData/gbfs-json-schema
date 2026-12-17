// Copyright 2026 MobilityData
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

// Names removed when versions[].version changed from an enum to a pattern, kept so existing code compiles.

package gbfs_versions

// Deprecated: use VersionEnum.
type GbfsVersionsVersion = VersionEnum

// Deprecated: use The32RC.
const Fluffy32RC = The32RC

// Deprecated: Version.Version is a string; the schema accepts any version matching a pattern.
type VersionVersion = string

// Deprecated: compare Version.Version with a string.
const (
	Purple32RC VersionVersion = "3.2-RC"
	The10      VersionVersion = "1.0"
	The11      VersionVersion = "1.1"
	The20      VersionVersion = "2.0"
	The21      VersionVersion = "2.1"
	The22      VersionVersion = "2.2"
	The23      VersionVersion = "2.3"
	The30      VersionVersion = "3.0"
	The31      VersionVersion = "3.1"
)
