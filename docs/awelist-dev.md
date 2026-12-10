# awelist.dev website plan

## Purpose and scope

A public, read-only software inventory is planned for `awelist.dev`. The site is a non-commercial hobby project. Low maintenance and predictable costs are preferred after the speed target is met. No accounts, votes, bookmarks, submissions, browse pages, or internal project pages are planned for the first release.

The website code will be kept in [`0xmzn/awelist`](https://github.com/0xmzn/awelist). The [`awelist-db`](https://github.com/0xmzn/awelist-db) snapshots will be used as the only data source. A snapshot is a published copy of the curated list data. Website deployment will be kept separate from snapshot production.

## Catalog

Libraries, frameworks, command-line tools, and apps will be included. Standalone blogs, articles, tutorials, documentation sites, and other directories will be excluded. A software project will not be excluded only because its statistics are missing.

GitHub and GitLab repositories will be used as initial candidates. List categories and descriptions will be used to exclude clear non-software entries. Unclear entries will be left out by default, and a small manual override file will be used for corrections. The rules will be tested on a labeled sample of real entries before launch.

One result will be shown per normalized project URL. The source lists will be retained. The project name, short description, source lists, and available star count will be shown. Missing statistics will be omitted. The project title will link to the project.

## Search experience

Search will be the only navigation into the inventory. No results will be shown before a query is entered. Results will be updated as the query is typed. A shareable query URL will be written when Enter is pressed.

Both project-name and task searches will be supported. Names, descriptions, list names, and category labels will be searched. Partial project names will be matched. Exact project-name matches will be given priority, followed by relevance. Popularity will be used to break ties. No sort menu, filter controls, special query syntax, broad typo correction, or semantic search is planned for the first release.

Enough results will be shown to fill the first screen. No fixed count of 200 is required. Loading more results as the visitor scrolls was proposed but not confirmed. The visual design is open.

## Performance and operation

Near-instant results are required. The working target is for 95% of searches to show results within 100 ms of a keystroke once the page is loaded, on a representative device near the server. First page load and long-distance performance will be measured separately. Raw queries will not be kept in persistent logs.

A single virtual private server (VPS) is preferred, not required. A small Go web app and a SQLite FTS5 index will be tested with the real catalog. FTS5 is SQLite's full-text search feature. The existing Go snapshot parser will be reused where practical. The existing CLI will not be changed for website users. A small HTML page with JavaScript for live search was proposed but not confirmed.

New snapshots will be picked up automatically. A replacement index will be built and checked separately from website deployments. The last valid index will be served if an update fails. The refresh schedule will follow the published snapshots. Individual lists are checked about once a week upstream.

## MCP

A Model Context Protocol (MCP) server is planned as a separate launch milestone. It will start as private, read-only access to the same inventory. A separate process that reads the same published index was proposed but not confirmed. The website launch will not be blocked by work on MCP.
