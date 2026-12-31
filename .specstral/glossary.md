# Glossary

**Fallback sweep**: the last pass over a value. It replaces only a fixed list of formats (such as emails and phone numbers) and values under a fixed list of field names. _Avoid_: sweep alone, detector, scan.
**Harmless value**: a made-up value of a test site that looks like personal data but is not, such as an amount or an image name, and that must stay in the output. _Avoid_: decoy, false positive.
**Invented word**: a word of made-up syllables in Latin letters, such as `tovema`, that replaces one word of a personal value. The same word gets the same invented word in the whole run. _Avoid_: fake name, pseudonym.
**Known value**: a login, email, name, or other personal value that the first pass collected from a place that a rule names. The tool replaces it everywhere in the dump. _Avoid_: known user, match.
**Name hint**: a word in a column, option, or key name, such as `email` or `last_name`, that tells the fallback sweep what kind of value the field holds. _Avoid_: secret name.
**Pack**: a YAML file with the rules for one product, such as WordPress core or one plugin. _Avoid_: provider, template.
**Planted value**: a made-up personal value or secret that the script of a test site puts into the site, and that must not be in the output. _Avoid_: canary, marker.
**Run key**: the random key that is made at the start of each run and held only in memory. All replacements come from it. _Avoid_: seed, salt.
**The two counts**: for a test site, the planted values that stay in the output, and the checks that fail in the WordPress copy. A pack is done when both are zero.
**Unfinished file**: the file next to the output that the tool writes to during a run. It gets the name of the output when it is complete. _Avoid_: temporary file, partial output.
**Unknown data**: a table, column, option, or key that no rule of a pack or of the project config names. _Avoid_: unruled data.
**Users table**: a table with the ten columns of the WordPress table `users`, with any name and prefix. _Avoid_: user table, `wp_users` (one name of it).
