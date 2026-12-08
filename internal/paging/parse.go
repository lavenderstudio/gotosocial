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

package paging

import (
	"errors"
	"strconv"

	"code.superseriousbusiness.org/gopkg/httputil"
	"code.superseriousbusiness.org/gotosocial/internal/gtserror"
)

// ParseIDPage parses an ID Page from a request context, returning BadRequest on error parsing.
// The min, max and default parameters define the page size limit minimum, maximum and default
// value, where a non-zero default will enforce paging for the endpoint on which this is called.
// While conversely, a zero default limit will not enforce paging, returning a nil page value.
// Note that offset paging is supported here, but only if provided with no ID fallback parameters.
func ParseIDPage(c *httputil.Context, min, max, _default int) (*Page, gtserror.WithCode) {

	// Extract request query parameters.
	sinceID, haveSince := getQuery(c, "since_id")
	minID, haveMin := getQuery(c, "min_id")
	maxID, haveMax := getQuery(c, "max_id")

	// Extract request limit parameter.
	limit, errWithCode := ParseLimit(c,
		min, max, _default)
	if errWithCode != nil {
		return nil, errWithCode
	}

	// Extract request offset parameter.
	offset, errWithCode := ParseOffset(c)
	if errWithCode != nil {
		return nil, errWithCode
	}

	switch {
	case haveMin:
		// A min_id was supplied, even if the value
		// itself is empty. This indicates ASC order.
		return &Page{
			Min:    MinID(minID),
			Max:    MaxID(maxID),
			Offset: offset,
			Limit:  limit,
		}, nil

	case haveMax || haveSince:
		// A max_id or since_id was supplied, even if the
		// value itself is empty. This indicates DESC order.
		return &Page{
			Min:    SinceID(sinceID),
			Max:    MaxID(maxID),
			Offset: offset,
			Limit:  limit,
		}, nil

	case limit == 0:
		if offset > 0 {
			const help = "paging requires a limit value"
			return nil, gtserror.NewErrorBadRequest(errors.New(help), help)
		}

		// No ID paging params provided, and no default
		// limit value which indicates paging not enforced.
		return nil, nil

	default:
		return &Page{
			Min:    SinceID(""),
			Max:    MaxID(""),
			Offset: offset,
			Limit:  limit,
		}, nil
	}
}

// ParseShortcodeDomainPage parses an emoji shortcode domain Page from a request context, returning BadRequest on error parsing.
// The min, max and default parameters define the page size limit minimum, maximum and default value where a non-zero default
// will enforce paging for the endpoint on which this is called. While conversely, a zero default limit will not enforce paging,
// returning a nil page value. Note that offset paging is supported here, but only if provided with no ID fallback parameters.
func ParseShortcodeDomainPage(c *httputil.Context, min, max, _default int) (*Page, gtserror.WithCode) {

	// Extract query parameters.
	minShortcode, _ := getQuery(c,
		"min_shortcode_domain")
	maxShortcode, _ := getQuery(c,
		"max_shortcode_domain")

	// Extract request limit parameter.
	limit, errWithCode := ParseLimit(c,
		min, max, _default)
	if errWithCode != nil {
		return nil, errWithCode
	}

	// Extract request offset parameter.
	offset, errWithCode := ParseOffset(c)
	if errWithCode != nil {
		return nil, errWithCode
	}

	if limit == 0 {
		// No ID paging params provided, and no default
		// limit value which indicates paging not enforced.
		return nil, nil
	}

	return &Page{
		Min:    MinShortcodeDomain(minShortcode),
		Max:    MaxShortcodeDomain(maxShortcode),
		Offset: offset,
		Limit:  limit,
	}, nil
}

// ParseOffsetPage parses an offset Page from a request context, returning BadRequest on error.
// The min, max and default parameters define the page size limit minimum, maximum and default
// value, where a non-zero default will enforce paging for the endpoint on which this is called.
// While conversely, a zero default limit will not enforce paging, returning a nil page value.
// Note that offset paging is supported here, but only if provided with no ID fallback parameters.
func ParseOffsetPage(c *httputil.Context, min, max, _default int) (*Page, gtserror.WithCode) {

	// Extract request limit parameter.
	limit, errWithCode := ParseLimit(c,
		min, max, _default)
	if errWithCode != nil {
		return nil, errWithCode
	}

	// Extract request offset parameter.
	offset, errWithCode := ParseOffset(c)
	if errWithCode != nil {
		return nil, errWithCode
	}

	if limit == 0 && offset > 0 {
		const help = "paging requires a limit value"
		return nil, gtserror.NewErrorBadRequest(errors.New(help), help)
	}

	// Return offset
	// paging value.
	return &Page{
		Offset: offset,
		Limit:  limit,
	}, nil
}

// ParseOffset ...
func ParseOffset(c *httputil.Context) (int, gtserror.WithCode) {

	// Get offset query parameter.
	str, ok := getQuery(c, "offset")
	if !ok {
		return 0, nil
	}

	// Attempt to parse offset.
	o, err := strconv.Atoi(str)
	if err != nil {
		const help = "bad integer offset value"
		return 0, gtserror.NewErrorBadRequest(err, help)
	}

	// Clamp
	// to zero.
	if o < 0 {
		o = 0
	}

	return o, nil
}

// ParseLimit parses the limit query parameter from a request context, returning BadRequest on error parsing and _default if zero limit given.
func ParseLimit(c *httputil.Context, min, max, _default int) (int, gtserror.WithCode) {

	// Get limit query parameter.
	str, ok := getQuery(c, "limit")
	if !ok {
		return _default, nil
	}

	// Attempt to parse limit int.
	i, err := strconv.Atoi(str)
	if err != nil {
		const help = "bad integer limit value"
		return 0, gtserror.NewErrorBadRequest(err, help)
	}

	switch {
	case i == 0:
		return _default, nil
	case i < min:
		return min, nil
	case i > max:
		return max, nil
	default:
		return i, nil
	}
}

func getQuery(c *httputil.Context, key string) (string, bool) {
	if err := c.ParseQuery(); err != nil {
		return "", false
	}
	if vs := c.QueryArray(key); len(vs) > 0 {
		return vs[0], true
	}
	return "", false
}
