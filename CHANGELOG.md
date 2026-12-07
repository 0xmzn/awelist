# Changelog

## [0.3.1](https://github.com/0xmzn/awelist/compare/v0.3.0...v0.3.1) (2026-12-07)


### Documentation

* advertise awelist as both a cli and a go package ([#25](https://github.com/0xmzn/awelist/issues/25)) ([7bb0473](https://github.com/0xmzn/awelist/commit/7bb0473f04ee89ac177453ac16c9595a2641c7de))
* restructure readme into cli and go-package sections ([#27](https://github.com/0xmzn/awelist/issues/27)) ([92246e6](https://github.com/0xmzn/awelist/commit/92246e60b592c53271bfa08e4e4fd5ab1ec9ef47))

## [0.3.0](https://github.com/0xmzn/awelist/compare/v0.2.0...v0.3.0) (2026-12-06)


### Features

* **cli:** add import command to create awelist.yaml from a readme ([#15](https://github.com/0xmzn/awelist/issues/15)) ([6d75951](https://github.com/0xmzn/awelist/commit/6d75951cb31f71f87b787a479383405807c37635))
* expose awelist api for external go clients ([#22](https://github.com/0xmzn/awelist/issues/22)) ([bf55e6a](https://github.com/0xmzn/awelist/commit/bf55e6a15096a761381c1f41953c0a8341984f01))
* **parse:** parse awesome list readmes into categories and links ([#13](https://github.com/0xmzn/awelist/issues/13)) ([9e8aa8b](https://github.com/0xmzn/awelist/commit/9e8aa8b77b15f0679e60a4f19e90e9f70230176d))


### Bug Fixes

* **enrich:** retry failed github batches in smaller pieces instead of aborting ([#16](https://github.com/0xmzn/awelist/issues/16)) ([31189aa](https://github.com/0xmzn/awelist/commit/31189aab53c343c39d4c41cf416180d892033b36))


### Documentation

* document the public awelist api ([#23](https://github.com/0xmzn/awelist/issues/23)) ([db7b3e9](https://github.com/0xmzn/awelist/commit/db7b3e974ca4cde91f48f04fa4e723613aac8733))

## [0.2.0](https://github.com/0xmzn/awelist/compare/v0.1.0...v0.2.0) (2026-12-06)


### ⚠ BREAKING CHANGES

* store per-repo stats in the lock file ([#12](https://github.com/0xmzn/awelist/issues/12))
* rename data files to awelist.yaml and awelist.lock ([#5](https://github.com/0xmzn/awelist/issues/5))

### Features

* rename data files to awelist.yaml and awelist.lock ([#5](https://github.com/0xmzn/awelist/issues/5)) ([3c1781f](https://github.com/0xmzn/awelist/commit/3c1781f1f1dbe683011abd6a88ee08d8d13a3240))
* store per-repo stats in the lock file ([#12](https://github.com/0xmzn/awelist/issues/12)) ([f8b9de9](https://github.com/0xmzn/awelist/commit/f8b9de92afcbb6cefce1c9e19ccfb97fb899ea66))


### Bug Fixes

* **enrich:** enrich every link that shares a url ([#10](https://github.com/0xmzn/awelist/issues/10)) ([f900b67](https://github.com/0xmzn/awelist/commit/f900b67af3be13e9a21dde4a786255bab854fead))
* **enrich:** normalize github and gitlab repo urls ([#11](https://github.com/0xmzn/awelist/issues/11)) ([db4652b](https://github.com/0xmzn/awelist/commit/db4652b2dfcc475a84465f8c1fd08dbab6b9277f))
