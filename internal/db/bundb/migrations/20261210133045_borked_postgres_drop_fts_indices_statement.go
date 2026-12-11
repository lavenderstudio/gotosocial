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

package migrations

import (
	"context"

	"code.superseriousbusiness.org/gotosocial/internal/db/postgres"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect"
)

func init() {
	up := func(ctx context.Context, db *bun.DB) error {
		switch db.Dialect().Name() {
		case dialect.SQLite:
			// this is a postgres-only operation.
			return nil

		case dialect.PG:
			// see: 20260825213641_add_sqlite_fts_tables.go
			// for an important note about why there's two
			// sets of FTS index creation migration files.
			if err := postgres.DropFtsIndices(ctx, db); //
			err != nil {
				return err
			} else if err := postgres.CreateFtsIndices(ctx, db); //
			err != nil {
				return err
			}
			return nil

		default:
			panic("unreachable")
		}
	}

	down := func(ctx context.Context, db *bun.DB) error {
		return nil
	}

	if err := Migrations.Register(up, down); err != nil {
		panic(err)
	}
}
