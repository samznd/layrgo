Slugs need a length limit, and they need to be unique. Please add two functions:

- Shorten(slug string, max int) string cuts a slug to at most max characters, between words. If the first word alone is too long, cut inside it.
- Unique(slug string, taken []string, max int) string returns the slug, shortened to max. If that one is taken, it adds -2, then -3 and so on until it finds a free one. The result, with its number, is never longer than max.

Slugs are plain ASCII, and max is always at least 10. Do this as planned work in separate units, because I want to review the two functions separately. You can commit your work on this branch.
