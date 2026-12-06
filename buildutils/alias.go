// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package buildutils

var (
	// DefaultBuilder is the default Builder.
	DefaultBuilder = Builder{}

	// Build is an alias for DefaultBuilder.Build.
	Build = DefaultBuilder.Build
)
