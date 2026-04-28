/**
# Copyright 2024 NVIDIA CORPORATION
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
**/

package discover

import (
	"fmt"
	"path/filepath"
)

const defaultLegacyLibPath = "/usr/lib/nvidia/tesla"

type libPathSymlinks struct {
	Discover
	hookCreator   HookCreator
	legacyLibPath string
}

// WithLibPathSymlinks decorates the provided discoverer to add a hook that
// creates backwards-compatibility symlinks from legacyLibPath/<lib> to the
// actual library paths.
func WithLibPathSymlinks(mounts Discover, hookCreator HookCreator, legacyLibPath string) Discover {
	if legacyLibPath == "" {
		legacyLibPath = defaultLegacyLibPath
	}
	return &libPathSymlinks{
		Discover:      mounts,
		hookCreator:   hookCreator,
		legacyLibPath: legacyLibPath,
	}
}

// Hooks returns hooks from the wrapped discoverer plus a hook to create
// library path compatibility symlinks.
func (d *libPathSymlinks) Hooks() ([]Hook, error) {
	hooks, err := d.Discover.Hooks()
	if err != nil {
		return nil, fmt.Errorf("failed to get hooks: %v", err)
	}

	mounts, err := d.Mounts()
	if err != nil {
		return nil, fmt.Errorf("failed to get library mounts: %v", err)
	}

	var links []string
	for _, mount := range mounts {
		basename := filepath.Base(mount.Path)
		link := fmt.Sprintf("%s::%s", mount.Path, filepath.Join(d.legacyLibPath, basename))
		links = append(links, link)
	}

	symlinkHook := d.hookCreator.Create(CreateLibSymlinksHook, links...)
	if symlinkHook != nil {
		hookList, _ := symlinkHook.Hooks()
		hooks = append(hooks, hookList...)
	}

	return hooks, nil
}
