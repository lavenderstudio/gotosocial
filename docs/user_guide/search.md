# Search

## Query formats

GotoSocial accepts several kinds of search query:

- `@username`: search for an account with the given username on any domain. Can return multiple results.
- `@username@domain`: search for a remote account with exact username and domain. Will only ever return 1 result at most.
- `https://example.org/some/arbitrary/url`: search for an account or post with the given URL. If the account or post hasn't already federated to GotoSocial, it will try to retrieve it. Will only ever return 1 result at most.
- `#hashtag_name`: search for a hashtag with the given hashtag name, or starting with the given hashtag name. Case insensitive. Can return multiple results.
- `any arbitrary text`: search for posts containing the text, hashtags containing the text, and accounts with usernames, display names, or bios containing the text, exactly as written. Both posts you've written as well as posts replying to you will be searched. Account bios will only be searched for accounts that you follow. Can return multiple results.

## Search operators

Arbitrary text queries may include the following search operators:

- `from:`: restrict results to statuses created by the specified author.
- `before:`: restrict results to statuses created before the specified date time.
- `after:`: restrict results to statuses created after the specified date time.
- `content:` for matching on status content.
- `content_warning:` for matching on status content warnings.
- `is:(reply|notreply)` for statuses that are / aren't replies.
- `is:(sensitive|notsensitive)` for statuses that are / aren't marked as sensitive.
- `is:(local|remote)` for statuses / accounts that are local / remote.
- `relation:(following|followers)` for statuses / accounts only by / that are in the user's following / followers list.
- `has:(media|nomedia)` for statuses that do / don't contain media.
- `has:(poll|nopoll)` for statuses that do / don't contain a poll.
- `username:` for accounts matching username.
- `domain:` for accounts matching domain.
- `note:` for accounts with a matching note.

For example, you can search for `sloth from:yourusername` to find your own posts about sloths.
