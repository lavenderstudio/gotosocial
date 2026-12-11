// GoToSocial
// Copyright (C) GoToSocial Authors admin@gotosocial.org
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package db

import (
	"context"

	"code.superseriousbusiness.org/gotosocial/internal/gtsmodel"
	"codeberg.org/gruf/go-longdur"
)

type DynamicConfig interface {
	// GetDynamicConfig gets/creates and gets the
	// dynamic config for this instance, or panics.
	GetDynamicConfig(ctx context.Context) *gtsmodel.DynamicConfig

	// UpdateDynamicConfig updates the dynamic config for this instance, using the given columns.
	UpdateDynamicConfig(ctx context.Context, dynamicConfig *gtsmodel.DynamicConfig, columns ...string) error

	// Fast dynamic configuration accessor methods, these are
	// preferred over GetDynamicConfig() unless you need multiple
	// fields at once, as it skips allocating a DynamicConfig{} model.
	GetInstanceSubscriptionsProcessCron(ctx context.Context) gtsmodel.CronExpression
	GetMediaCleanupCron(ctx context.Context) gtsmodel.CronExpression
	GetMediaRemoteCacheDuration(ctx context.Context) longdur.Duration
	GetStatusesCleanupCron(ctx context.Context) gtsmodel.CronExpression
	GetStatusesCleanupRemoteOlderThan(ctx context.Context) longdur.Duration
}
