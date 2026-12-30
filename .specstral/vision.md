# Vision

## Problem

A copy of a production WordPress database is the fastest way to debug a site, study a hack, develop locally, or give an AI service the real context. The dump holds customers, orders, password hashes, and API keys, so handing it to an agency, a freelancer, a support team, or an AI service is a privacy and security risk.

The first version of this tool (0.0.1 to 0.8.2) did not solve this. Data with rules was safe, but data without rules was not, and its README said that the copy must stay with the user.

## Users

- WordPress developers, agencies, and support teams who make or receive database dumps. They run the tool mostly on their own machine, and less often on a server.
- Today they share raw dumps, write one-off SQL scripts, or clean a staging copy that first holds the raw data.

## Outcome

- The user runs one command on a dump file and gets a dump that they can share after reading the report. It imports into a blank site, and WordPress works on it.
- The user knows what the tool did. The report lists what was replaced, emptied, and kept, and the docs list the known limits. The tool never promises that a copy is "anonymous".
- The user can see before the run which tables would be emptied, and which plugins have no rules. A few lines of project config keep a table or add a rule for a custom plugin.
- The packs grow plugin by plugin: WordPress core first, then WooCommerce and other common plugins.
