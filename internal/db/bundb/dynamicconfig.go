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

package bundb

import (
	"context"
	"errors"

	"code.superseriousbusiness.org/gotosocial/internal/db"
	"code.superseriousbusiness.org/gotosocial/internal/gtserror"
	"code.superseriousbusiness.org/gotosocial/internal/gtsmodel"
	"code.superseriousbusiness.org/gotosocial/internal/state"
	"codeberg.org/gruf/go-longdur"
	"github.com/uptrace/bun"
)

type dynamicConfigDB struct {
	db    *bun.DB
	state *state.State
}

func (dc *dynamicConfigDB) GetDynamicConfig(ctx context.Context) *gtsmodel.DynamicConfig {
	// Check if dynamic configuration pointer already hydrated.
	if conf := dc.state.Caches.DB.DynamicConfig.Load(); conf != nil {

		// Return a COPY of config at ptr.
		conf2 := new(gtsmodel.DynamicConfig)
		(*conf2) = (*conf)
		return conf2
	}

	// Allocate new configuration model.
	conf := new(gtsmodel.DynamicConfig)

	// Try load existing
	// config from database.
	err := dc.db.NewSelect().
		Model(conf).
		Limit(1).
		Scan(ctx)

	// If no config exists, attempt insert.
	if errors.Is(err, db.ErrNoEntries) {
		conf.ID = 1

		// Insert new config entry.
		_, err = dc.db.NewInsert().
			Model(conf).
			Exec(ctx)

		// We were beaten to punch by a racing
		// goroutine, try to select ONE more time.
		// Any further error type is irrecoverable.
		if errors.Is(err, db.ErrAlreadyExists) {
			err = dc.db.NewSelect().
				Model(conf).
				Limit(1).
				Scan(ctx)
		}
	}

	// Any error here
	// is unrecoverable.
	if err != nil {
		panic(gtserror.Wrap(err))
	}

	// Store configuration in atomic cache ptr.
	dc.state.Caches.DB.DynamicConfig.Store(conf)

	// Return a COPY of config at ptr.
	conf2 := new(gtsmodel.DynamicConfig)
	(*conf2) = (*conf)
	return conf2
}

func (dc *dynamicConfigDB) GetInstanceSubscriptionsProcessCron(ctx context.Context) gtsmodel.CronExpression {
	if conf := dc.state.Caches.DB.DynamicConfig.Load(); conf != nil {

		// Fast inline-able path returning cached field.
		return conf.InstanceSubscriptionsProcessCron
	}

	// Slower database load path.
	conf := dc.GetDynamicConfig(ctx)
	return conf.InstanceSubscriptionsProcessCron
}

func (dc *dynamicConfigDB) GetMediaCleanupCron(ctx context.Context) gtsmodel.CronExpression {
	if conf := dc.state.Caches.DB.DynamicConfig.Load(); conf != nil {

		// Fast inline-able path
		// returning cached field.
		return conf.MediaCleanupCron
	}

	// Slower database load path.
	conf := dc.GetDynamicConfig(ctx)
	return conf.MediaCleanupCron
}

func (dc *dynamicConfigDB) GetMediaRemoteCacheDuration(ctx context.Context) longdur.Duration {
	if conf := dc.state.Caches.DB.DynamicConfig.Load(); conf != nil {

		// Fast inline-able path
		// returning cached field.
		return conf.MediaRemoteCacheDuration
	}

	// Slower database load path.
	conf := dc.GetDynamicConfig(ctx)
	return conf.MediaRemoteCacheDuration
}

func (dc *dynamicConfigDB) GetStatusesCleanupCron(ctx context.Context) gtsmodel.CronExpression {
	if conf := dc.state.Caches.DB.DynamicConfig.Load(); conf != nil {

		// Fast inline-able path
		// returning cached field.
		return conf.StatusesCleanupCron
	}

	// Slower database load path.
	conf := dc.GetDynamicConfig(ctx)
	return conf.StatusesCleanupCron
}

func (dc *dynamicConfigDB) GetStatusesCleanupRemoteOlderThan(ctx context.Context) longdur.Duration {
	if conf := dc.state.Caches.DB.DynamicConfig.Load(); conf != nil {

		// Fast inline-able path returning cached field.
		return conf.StatusesCleanupRemoteOlderThan
	}

	// Slower database load path.
	conf := dc.GetDynamicConfig(ctx)
	return conf.StatusesCleanupRemoteOlderThan
}

func (dc *dynamicConfigDB) UpdateDynamicConfig(
	ctx context.Context,
	conf *gtsmodel.DynamicConfig,
	columns ...string,
) (err error) {
	defer func() {
		if err != nil {

			// Don't store conf on error,
			// simply invalidate existing.
			conf = nil
		} else {

			// Take our own copy of provided ptr.
			conf2 := new(gtsmodel.DynamicConfig)
			(*conf2) = (*conf)
			conf = conf2
		}

		// On return ensure existing cache updated.
		dc.state.Caches.DB.DynamicConfig.Store(conf)
	}()

	// Update config in the db.
	_, err = dc.db.NewUpdate().
		Model(conf).
		Column(columns...).
		WherePK().
		Exec(ctx)
	return err
}
