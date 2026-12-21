# Changelog

## [1.15.0](https://github.com/shopware/shopware-operator/compare/1.14.0...v1.15.0) (2026-12-21)


### Features

* add sqs ([ed55e52](https://github.com/shopware/shopware-operator/commit/ed55e52fd0e489738f484a0247a3923a52291593))


### Bug Fixes

* remove DSNSecretRef ([6bd5390](https://github.com/shopware/shopware-operator/commit/6bd539066608e550a464fe349e3814f0b217fd56))

## [1.14.0](https://github.com/shopware/shopware-operator/compare/1.13.0...v1.14.0) (2026-12-15)


### Features

* add support for extra-objects in helm chart ([c0029f1](https://github.com/shopware/shopware-operator/commit/c0029f1eee6eea6fd77f143f3ab46fd9467f3bc8))
* add support for extra-objects in helm chart ([cb5ec94](https://github.com/shopware/shopware-operator/commit/cb5ec941f918b4b137415c0acbb7f617e2e45497))

## [1.13.0](https://github.com/shopware/shopware-operator/compare/1.12.4...v1.13.0) (2026-11-26)


### Features

* add keepalive feature ([65249d4](https://github.com/shopware/shopware-operator/commit/65249d41007351471bdc9b3a7abf62af003bae80))


### Bug Fixes

* remove failed queue ([9c822df](https://github.com/shopware/shopware-operator/commit/9c822dfcfc237596ac0f0c9b16775eaf18a5b3e3))
* remove failed queue ([f1562f9](https://github.com/shopware/shopware-operator/commit/f1562f90dbe655eef7c841343ef336e8d2239447))

## [1.12.4](https://github.com/shopware/shopware-operator/compare/1.12.3...v1.12.4) (2026-11-12)


### Bug Fixes

* make short reconciles ([6b7bc26](https://github.com/shopware/shopware-operator/commit/6b7bc263411a3bf3d5182e038862e0d889cd12e9))
* make short reconciles ([f76d612](https://github.com/shopware/shopware-operator/commit/f76d61253f199dbadbbb72d8a941883ee561752c))
* **snapshot:** refresh credentials and tweak ephemeral storage ([#286](https://github.com/shopware/shopware-operator/issues/286)) ([f1687bf](https://github.com/shopware/shopware-operator/commit/f1687bf49d675ff9950bb5e4bc94b1de3f913789))

## [1.12.3](https://github.com/shopware/shopware-operator/compare/1.12.2...v1.12.3) (2026-11-10)


### Bug Fixes

* length check for names ([96c12bf](https://github.com/shopware/shopware-operator/commit/96c12bf28eec2733c30339539f47a2ff70d1b13e))
* length check for names ([16e28d0](https://github.com/shopware/shopware-operator/commit/16e28d06386fb981d1d54c47e992cf6c1643e79e))
* secret changes trigger new deployment rollout ([549b7a0](https://github.com/shopware/shopware-operator/commit/549b7a0b1cedd25a65396aa64bac3852d802aa0e))

## [1.12.2](https://github.com/shopware/shopware-operator/compare/1.12.1...v1.12.2) (2026-11-05)


### Bug Fixes

* reconciles only on changes ([860e29c](https://github.com/shopware/shopware-operator/commit/860e29c15da0382f08667753d9828046d5be25f2))
* reconciles only on changes ([53055bb](https://github.com/shopware/shopware-operator/commit/53055bbefa528466c3b5e4cfc5c27216d379ae6f))
* worker gracefull shutdown ([1b9653b](https://github.com/shopware/shopware-operator/commit/1b9653b371bccce407cb21b4cdde0c3775c7a7fc))
* worker gracefull shutdown ([35df703](https://github.com/shopware/shopware-operator/commit/35df7039c0f657de28f932f01acecfe9ee7a350a))

## [1.12.1](https://github.com/shopware/shopware-operator/compare/1.12.0...v1.12.1) (2026-11-02)


### Bug Fixes

* safe guard for fpm envs ([81eea87](https://github.com/shopware/shopware-operator/commit/81eea87ed7f3312761f0b384c6ebfd1c845c619e))

## [1.12.0](https://github.com/shopware/shopware-operator/compare/1.11.2...v1.12.0) (2026-10-22)


### Features

* add tracing ([cf6f303](https://github.com/shopware/shopware-operator/commit/cf6f303d6bafab2e49b3a0891c37001c62180bba))
* add tracing ([bdf702d](https://github.com/shopware/shopware-operator/commit/bdf702dd26983d5a37437e5b0366ca4b41b20b27))


### Bug Fixes

* use opensearch enable spec to add secret ([46a8f11](https://github.com/shopware/shopware-operator/commit/46a8f110519a707ad3dccb5d34ec36fdd10c1adb))

## [1.11.2](https://github.com/shopware/shopware-operator/compare/1.11.1...v1.11.2) (2026-10-19)


### Bug Fixes

* add gomemlimit to deployment ([1789b23](https://github.com/shopware/shopware-operator/commit/1789b23c6b573b5a5ff93efa2951667e30453d5b))
* pdb issue when keda is enabled ([2bbdafe](https://github.com/shopware/shopware-operator/commit/2bbdafe44a4411fcfe7188fc6db3bf88ae67ec78))
* pdb issue when keda is enabled ([d86e18c](https://github.com/shopware/shopware-operator/commit/d86e18cddf3d45549060453b640ee681f8818a9c))
* skip any output around messenger:stats output ([7506aaa](https://github.com/shopware/shopware-operator/commit/7506aaa0a06373cd3d89122ba733f49f9a8a3050))
* skip any output around messenger:stats output ([f6b7c4b](https://github.com/shopware/shopware-operator/commit/f6b7c4b828f9cfc537df56b2e8b10ee2540aa8d3))

## [1.11.1](https://github.com/shopware/shopware-operator/compare/1.11.0...v1.11.1) (2026-10-15)


### Bug Fixes

* add type and status to condiction for execs ([899c117](https://github.com/shopware/shopware-operator/commit/899c1179c56c7c7e8fbf5a6b41d13b88aac2eb7e))
* add type and status to condiction for execs ([6d2a728](https://github.com/shopware/shopware-operator/commit/6d2a728ba379a906b2a0aab1d87fe85e885d9eba))
* Stop defaulting TIDEWAYS_SERVICE to shopware ([cd12919](https://github.com/shopware/shopware-operator/commit/cd12919b4bcbb12e8119ac8483076475c9ab42c0))
* Stop defaulting TIDEWAYS_SERVICE to shopware ([25a1fbc](https://github.com/shopware/shopware-operator/commit/25a1fbc9f3829a83db72cfc8597c71d6a4262a4b))

## [1.11.0](https://github.com/shopware/shopware-operator/compare/1.10.0...v1.11.0) (2026-10-09)


### Features

* add lifecycle for gracefull shutdown ([ec03012](https://github.com/shopware/shopware-operator/commit/ec0301201c8ddea94582d940e40772402b66feb3))
* make cleanup of StoreExecs configurable in CR ([ffb863d](https://github.com/shopware/shopware-operator/commit/ffb863df3194b990e2ebdbecad504d7070cfaffc))
* make StoreExec and StoreDebugInstance cleanup configurable per CR ([0be3597](https://github.com/shopware/shopware-operator/commit/0be35973f3f2340487b372ee899cd25d7effdf03))
* remove CleanupGracePeriod and streamline behaviour of StoreDebugInstance with StoreExecs ([e6fa02e](https://github.com/shopware/shopware-operator/commit/e6fa02e1b337f7c87715e934a5f0b49ac32ee7d0))


### Bug Fixes

* add debug instances in error state to cleanup cycle ([a314be6](https://github.com/shopware/shopware-operator/commit/a314be66cf76c2d9a73f300328a4578497ba64dc))
* add duration validation to prevent nonsense ([a203ad0](https://github.com/shopware/shopware-operator/commit/a203ad00dd12a21376b99018603e722339d5abc0))
* long reconcile after migration ([0400c12](https://github.com/shopware/shopware-operator/commit/0400c1289ccef9904064971bd01eddf9f8c51663))
* Review comments ([4d0f90d](https://github.com/shopware/shopware-operator/commit/4d0f90d8ad1f45b50b99dfae94060450508c16c9))

## [1.10.0](https://github.com/shopware/shopware-operator/compare/1.9.0...v1.10.0) (2026-10-07)


### Features

* change admin & storefront liveness probe to Caddy healthz ([023e72a](https://github.com/shopware/shopware-operator/commit/023e72aba597984f16a5c49be3a9d3bf920154e1))
* change admin & storefront liveness probe to Caddy healthz ([ac48ac2](https://github.com/shopware/shopware-operator/commit/ac48ac25ac1ab77788378f1eb7920e54b2b06f03))


### Bug Fixes

* add tests for manager ([b6098f0](https://github.com/shopware/shopware-operator/commit/b6098f029a64f655c244715cc48cd5a2875a384f))
* only cleanup if operator has keda enabled ([03abd73](https://github.com/shopware/shopware-operator/commit/03abd73d9e900ec6b0a27fb53f13c78c99183829))
* print env warnings correctly ([2aa8570](https://github.com/shopware/shopware-operator/commit/2aa857048c6c513b73878533db75b1caf21023d0))

## [1.9.0](https://github.com/shopware/shopware-operator/compare/1.8.1...v1.9.0) (2026-09-21)


### Features

* add keda scaling, moved controler logic to manager ([169e92c](https://github.com/shopware/shopware-operator/commit/169e92c94383c237caba459d4c88b62d49708c5d))


### Bug Fixes

* add consumer to worker ([c6733fe](https://github.com/shopware/shopware-operator/commit/c6733fe4c01a597c9dc2043a8553b801eb7496f6))
* again keda and delete old resources if keda gets disabled ([5fcceea](https://github.com/shopware/shopware-operator/commit/5fcceeabb539ae90fa1701dfb51b7cfccb5da4e6))
* change the label selector back ([fded11d](https://github.com/shopware/shopware-operator/commit/fded11d172c98d06313c4115402f6551089d0275))
* cleanup worker only if queue has no errors ([5f8c9f9](https://github.com/shopware/shopware-operator/commit/5f8c9f915023aeeb30f68623d62ba7ee96492036))
* concurrency cache not under mutex ([d3f427b](https://github.com/shopware/shopware-operator/commit/d3f427bcf4d31d09410b9e0a501a7a55a4e911f4))
* concurrency with metrics and queues ([3e3e458](https://github.com/shopware/shopware-operator/commit/3e3e45814ec3f5dd7cab1bac60c68238f54b60e3))
* db connection check ([70bfb70](https://github.com/shopware/shopware-operator/commit/70bfb7014ed1b73ffaa76f9c98b31c2d68192928))
* delete queues in metrics ([28d816a](https://github.com/shopware/shopware-operator/commit/28d816ac2e698cbe6ed924560e705fb9b467c81f))
* deployment scaling not trigger update store status ([a0ba4e0](https://github.com/shopware/shopware-operator/commit/a0ba4e0faff5924dde6539930295f2c7e8e2ea95))
* disable webhook by default ([93040d1](https://github.com/shopware/shopware-operator/commit/93040d1c87f8d77dc935b428c5b0087b19b2a1a3))
* disable webhook per default ([64fc8ff](https://github.com/shopware/shopware-operator/commit/64fc8ff469f840d9e737b9843f60bee4061a919e))
* if deployment is scaling we set it to running state ([7e506b9](https://github.com/shopware/shopware-operator/commit/7e506b9bb627ca47e26a3e18d99370d929782717))
* label issue, only use resources attached to the same shop ([3cd38fc](https://github.com/shopware/shopware-operator/commit/3cd38fc2d71925e3e69d537b094d04deb444b7c6))
* log ([8f95052](https://github.com/shopware/shopware-operator/commit/8f95052a27fa86d2235365394237535117544f3a))
* missing logger in controllers, also add component to it ([4b15fa6](https://github.com/shopware/shopware-operator/commit/4b15fa6d0e72a63a8b130ff2a90d76f274165ca9))
* only split queue if keda scaling is set by shop ([5012ec4](https://github.com/shopware/shopware-operator/commit/5012ec4ca5dd4b92d6249ec98fd1d72407799c7b))
* remove consumer solved in config ([ba02254](https://github.com/shopware/shopware-operator/commit/ba022548482b4aeca2fd1ddd7cb9e1b325a1c7a9))
* uniqueness for worker ([991f927](https://github.com/shopware/shopware-operator/commit/991f9277ccb48275d8cf06cedea58cfe7d8cd9a2))
* use -vv for worker script ([0d0c9d0](https://github.com/shopware/shopware-operator/commit/0d0c9d04cfcf522f81f2564b8e952386b33b2b83))

## [1.8.1](https://github.com/shopware/shopware-operator/compare/1.8.0...v1.8.1) (2026-09-11)


### Bug Fixes

* **snapshot-restore:** not using empemeral storage ([#251](https://github.com/shopware/shopware-operator/issues/251)) ([0fa515f](https://github.com/shopware/shopware-operator/commit/0fa515f54d4ff03d3e42234b1cd92dfe048aba86))

## [1.8.0](https://github.com/shopware/shopware-operator/compare/1.7.2...v1.8.0) (2026-09-04)


### Features

* adds tideways support ([c8927f1](https://github.com/shopware/shopware-operator/commit/c8927f131b0df63b385a4420d0fa6d69da656f5a))


### Bug Fixes

* propagate snapshot annotations to pods ([031893f](https://github.com/shopware/shopware-operator/commit/031893fcba1447ba050cceb2e2b533087ba0c1bf))
* propagate snapshot annotations to pods ([1610eb0](https://github.com/shopware/shopware-operator/commit/1610eb0c218721903f27da7feb6f92fb0b030a8f))

## [1.7.2](https://github.com/shopware/shopware-operator/compare/1.7.1...v1.7.2) (2026-08-27)


### Bug Fixes

* make pipeline faster but more expensive ([4f89cb2](https://github.com/shopware/shopware-operator/commit/4f89cb2fceda4c28358b1fcccfec1545cf1f244f))
* remove webhook from consume ([391940a](https://github.com/shopware/shopware-operator/commit/391940ac2458ed652916f1d8f7ac9f61d9edfa94))

## [1.7.1](https://github.com/shopware/shopware-operator/compare/1.7.0...v1.7.1) (2026-08-26)


### Bug Fixes

* consume only default messenges and don't consume scheduled-tasks ([69d9fc9](https://github.com/shopware/shopware-operator/commit/69d9fc9bc5a3d47a4fbaff5a0455f59d4b90e5ef))
* consume only default messenges and don't consume scheduled-tasks ([c1e7c7e](https://github.com/shopware/shopware-operator/commit/c1e7c7efdaa98c94ce9b24282e762060065ec519))
* deployment helper timeout to low for dal:refresh:index ([585c9fe](https://github.com/shopware/shopware-operator/commit/585c9fe27f3280b1bc2556fe130fd4b5edef8c2d))
* deployment helper timeout to low for dal:refresh:index ([dfdd2a0](https://github.com/shopware/shopware-operator/commit/dfdd2a0bb195140fe34197cdcd7b47fefcb24854))

## [1.7.0](https://github.com/shopware/shopware-operator/compare/1.6.0...v1.7.0) (2026-08-14)


### Features

* add disable snippet sync for deployment helper ([32efea9](https://github.com/shopware/shopware-operator/commit/32efea9b0b484f6dca0069e96549bd9ceff3f71d))
* add helm-chart push ([7faf3fb](https://github.com/shopware/shopware-operator/commit/7faf3fb15c4b399c898265769ce54abf5b2f2fed))
* add metrics support ([59e8b09](https://github.com/shopware/shopware-operator/commit/59e8b09694c0887fd9a16781333e25f04512cf77))
* add prometheus metrics ([0221393](https://github.com/shopware/shopware-operator/commit/02213930ff8d9fc16265496fc66bebc5a938e44f))


### Bug Fixes

* make shop config optional ([c18fa76](https://github.com/shopware/shopware-operator/commit/c18fa7647f56c2de463263887fc880acf26cc5bc))

## [1.6.0](https://github.com/shopware/shopware-operator/compare/1.5.2...v1.6.0) (2026-08-13)


### Features

* support secret ref for admin credentials ([3f578f6](https://github.com/shopware/shopware-operator/commit/3f578f6b0dc4e1850cbd5b7b50bbb715d17e2cec))
* support secret ref for admin credentials ([8ac32b9](https://github.com/shopware/shopware-operator/commit/8ac32b9433d9b8e89b44f87e25cbd172ea51c2d4))

## [1.5.2](https://github.com/shopware/shopware-operator/compare/1.5.1...v1.5.2) (2026-07-31)


### Bug Fixes

* **release:** avoid jq ARG_MAX on CRD payload; self-heal release branch ([eaa86c0](https://github.com/shopware/shopware-operator/commit/eaa86c021754e27ea5a3d4eea8429a04a5b207c0))
* **release:** avoid jq ARG_MAX on CRD payload; self-heal release branch ([f0ebdc0](https://github.com/shopware/shopware-operator/commit/f0ebdc0ec7235d30a4b2e09f1d1fd8216916258a))

## [1.5.1](https://github.com/shopware/shopware-operator/compare/1.5.0...v1.5.1) (2026-07-31)


### Bug Fixes

* **release:** avoid jq ARG_MAX limit encoding CRD files ([02e2400](https://github.com/shopware/shopware-operator/commit/02e24003f61a99924696ee685fcdaa50a578354e))
* **release:** avoid jq ARG_MAX limit when encoding CRD files ([b7c0378](https://github.com/shopware/shopware-operator/commit/b7c03789cdbe1fa7267318ed51c232c98a955b1c))

## [1.5.0](https://github.com/shopware/shopware-operator/compare/1.4.1...v1.5.0) (2026-07-31)


### Features

* add LOCK_DSN support and optimized php settings ([b97d376](https://github.com/shopware/shopware-operator/commit/b97d3760cd01a81e1caa568a1b3a6f2272b97dc9))
* add LOCK_DSN support, rework probes & optimize php settings ([80d7946](https://github.com/shopware/shopware-operator/commit/80d79468f8a5fe77a5066850eb9526a59c0bcf1a))
* add LOCK_DSN support, rework probes & optimize php settings ([b97d376](https://github.com/shopware/shopware-operator/commit/b97d3760cd01a81e1caa568a1b3a6f2272b97dc9))


### Bug Fixes

* merge volumeMounts ([b97d376](https://github.com/shopware/shopware-operator/commit/b97d3760cd01a81e1caa568a1b3a6f2272b97dc9))
* only merge volume / volumeMounts by name ([a40cefe](https://github.com/shopware/shopware-operator/commit/a40cefe47d771ccabde37b572ae704cdcf201f7f))

## [1.4.1](https://github.com/shopware/shopware-operator/compare/1.4.0...v1.4.1) (2026-07-30)


### Bug Fixes

* support multiple operator installations with webhook ([bc4764f](https://github.com/shopware/shopware-operator/commit/bc4764fb2d449ba429272a1a8875440606864e8a))

## [1.4.0](https://github.com/shopware/shopware-operator/compare/1.3.0...v1.4.0) (2026-07-29)


### Features

* add validating webhook ([cd01631](https://github.com/shopware/shopware-operator/commit/cd016315a7de777453a18bbed92205586f25b41a))
* add validating webhook ([d09d517](https://github.com/shopware/shopware-operator/commit/d09d517e1f1a6e73a853fc2aab9a8975de6fce5f))


### Bug Fixes

* disable webhooks locally ([fb3bfa8](https://github.com/shopware/shopware-operator/commit/fb3bfa8f8271f23b665c926fa4c3e32fee24247f))
* worker restart after 5 minutes ([6ae4f0b](https://github.com/shopware/shopware-operator/commit/6ae4f0b88541f6248801095fcf0710c254848201))
* worker restart after 5 minutes ([cc37a4b](https://github.com/shopware/shopware-operator/commit/cc37a4bac04de0999fbfbb7af848181014026879))

## [1.3.0](https://github.com/shopware/shopware-operator/compare/1.2.0...v1.3.0) (2026-07-14)


### Features

* database tls support ([496afb3](https://github.com/shopware/shopware-operator/commit/496afb3f3f2364f0c990bfda993aceb0198973b4))
* database tls support ([d812d2c](https://github.com/shopware/shopware-operator/commit/d812d2c11d5731ab2ecbb56d4b2262eefcd9cc55))


### Bug Fixes

* add crd check to also work without gateway api crds ([2ae5e49](https://github.com/shopware/shopware-operator/commit/2ae5e4970cfa35f426b4b1ef3a777d1be343e954))
* deprecate SSLMode ([cde8086](https://github.com/shopware/shopware-operator/commit/cde8086be77728b0db599a26f0f6ecbaa92bc87e))
* memory limit for worker and use 90% of the container mem ([6f72c87](https://github.com/shopware/shopware-operator/commit/6f72c87fdae037b35c1858ad31a4b69b4d47e4a5))
* memory limit for worker and use 90% of the container mem ([59ce262](https://github.com/shopware/shopware-operator/commit/59ce262bd87a1ab5be2400fe5bf1d03fefe9205a))
* remove gatewayapi need ([a50822f](https://github.com/shopware/shopware-operator/commit/a50822f01a0f7a26710cb2ca9db83a86900a736e))

## [1.2.0](https://github.com/shopware/shopware-operator/compare/v1.1.1...v1.2.0) (2026-06-09)


### Features

* add admin opensearch-admin-url ([a43d807](https://github.com/shopware/shopware-operator/commit/a43d807fc9665373ab142344c04ed8a29c664682))
* add admin opensearch-admin-url ([681a2c1](https://github.com/shopware/shopware-operator/commit/681a2c19125d49438ebdb43de59fc6993b9554ca))
* add crd skip for values.yaml ([cb43169](https://github.com/shopware/shopware-operator/commit/cb43169d617bc2e8daaf3f300061846649583961))
* add deployment status ([269a7f0](https://github.com/shopware/shopware-operator/commit/269a7f057721e281dbf7ab96799ca4fc545a8085))
* add deployment status ([a8a7c65](https://github.com/shopware/shopware-operator/commit/a8a7c65004213aa3e467a98414f70b925a283b76))
* add diffing log ([c439a79](https://github.com/shopware/shopware-operator/commit/c439a79cbb3638ac5431512639213cfb943aa350))
* add env util for copy environemt variables ([44dff69](https://github.com/shopware/shopware-operator/commit/44dff69bb40c119defe6fd1bb14f9d355ce38054))
* add error state for jobs ([bdb307f](https://github.com/shopware/shopware-operator/commit/bdb307fb5ee660f943897d4ddc4edaa2ef055685))
* add event publishing ([350aa2c](https://github.com/shopware/shopware-operator/commit/350aa2c3d9b95e07047a5775736d54495e6cf0e0))
* add event to operator ([f87fac5](https://github.com/shopware/shopware-operator/commit/f87fac53e1fca73635a0b62eeae244665228fabd))
* add examples ([3d676c3](https://github.com/shopware/shopware-operator/commit/3d676c344e884dc016e47abf50af038d7ed178b5))
* add fastly to api ([3ab2988](https://github.com/shopware/shopware-operator/commit/3ab298813dccb828f7d4b35b1ed37a28827832e0))
* add gateway support ([cba8798](https://github.com/shopware/shopware-operator/commit/cba8798debc417708775d030f0fe6593b448bfa8))
* add gen file to ignore ([b4671f9](https://github.com/shopware/shopware-operator/commit/b4671f96f59dcda1e60e0bef058dc86d0232a802))
* add go test ([4b5ed90](https://github.com/shopware/shopware-operator/commit/4b5ed90ab7fd16d40cbf06c964cb1debe6ccd1f0))
* add helm nats configuration ([2aad8d9](https://github.com/shopware/shopware-operator/commit/2aad8d93cc81cabc422a35bbade9504c8cfa27fa))
* add helm tests ([cb1a434](https://github.com/shopware/shopware-operator/commit/cb1a434916d438a7c4f8db1153139e340142f78e))
* add helm tests ([ea41099](https://github.com/shopware/shopware-operator/commit/ea41099b7e7c359d63711d084cd2ad5fa1702a44))
* Add InitContainers field to ContainerSpec ([64c9c99](https://github.com/shopware/shopware-operator/commit/64c9c991c1cddb0e60e3ec828b7fbfef16068483))
* Add InitContainers field to ContainerSpec and update SetupJob function ([e343504](https://github.com/shopware/shopware-operator/commit/e343504ff02e23f294551b70beda55c49994be5c))
* add MESSENGER_CONSUMER_NAME env var ([42e5197](https://github.com/shopware/shopware-operator/commit/42e5197bae8220a4477891ee8169676b5bd7862e))
* add more logs for when we get triggered from external resources ([54cb5f6](https://github.com/shopware/shopware-operator/commit/54cb5f6d3410d2ac4bf7306d06251d482181649b))
* add more logs to object change ([d28acdd](https://github.com/shopware/shopware-operator/commit/d28acdd5a8a1dbd406c1617832aecf530d338d68))
* add more visibility for deployment updates ([dbd8482](https://github.com/shopware/shopware-operator/commit/dbd84826b8e0e3a35699bdf0378152100985b83f))
* add multiple hosts option ([e96181f](https://github.com/shopware/shopware-operator/commit/e96181f72e28763f7b0d19f5d437eec47a3dfb55))
* add multiple hosts to ingess ([9f53096](https://github.com/shopware/shopware-operator/commit/9f53096556f2fd45459a9cf7d51312656ab06b18))
* add namespace to gateway ([2b032b3](https://github.com/shopware/shopware-operator/commit/2b032b39ae6fc9c050475288672c00042759aa39))
* add new env for persistent database connection ([f147796](https://github.com/shopware/shopware-operator/commit/f14779681463ed3ec4f934d427ad8a292333823b))
* add opensearch ([480d30b](https://github.com/shopware/shopware-operator/commit/480d30bda16b05098a460ad8b328ae325f391cba))
* add opensearch ([eb69ee1](https://github.com/shopware/shopware-operator/commit/eb69ee1daf9d567e5b04ad2b6e9688c827f944b4))
* add options for database connection string ([ae71dcf](https://github.com/shopware/shopware-operator/commit/ae71dcfa7dca7be4ddef5b288ae1d2f2b2367de1))
* add overwriting container spec for deployment and job ([8313525](https://github.com/shopware/shopware-operator/commit/83135256b6bb1017852818c7cb076df4aba028d9))
* add pdb ([dbe99e3](https://github.com/shopware/shopware-operator/commit/dbe99e3ba9de9ee427166a1ed15c132fee812aa8))
* add possibility to disable job deletion ([89bf3dc](https://github.com/shopware/shopware-operator/commit/89bf3dc2b85fcfa024f47484d25b5af14ade49b5))
* add possibility to disable job deletion ([422d740](https://github.com/shopware/shopware-operator/commit/422d7408b35db8ef76fb680704397f4522a92487))
* add predicate for updates on reconcile ([6a99ae5](https://github.com/shopware/shopware-operator/commit/6a99ae556cd9388d84bde8e6c0eceaba4a14fe2c))
* add scheduled task ([ff1ea24](https://github.com/shopware/shopware-operator/commit/ff1ea24aaca0fc9ea4400d17c14f8b627e54384a))
* add scheduled task ([4c92cb6](https://github.com/shopware/shopware-operator/commit/4c92cb6fd9879e73954982d39179c692a9719583))
* add section to gateway ([faf6493](https://github.com/shopware/shopware-operator/commit/faf6493b4b7d6b030322ba49a8da8bfa947bf839))
* add snapshot resources ([a22cf1f](https://github.com/shopware/shopware-operator/commit/a22cf1f4fb9bc8ace6ee5857361ea40dfc056884))
* add snapshot resources ([3477cdf](https://github.com/shopware/shopware-operator/commit/3477cdf93faa3074fa9c8396e301956c03f9cd9b))
* add ssl mode ([d68beeb](https://github.com/shopware/shopware-operator/commit/d68beebccb76520c9a331f3148b53998611acfad))
* add state wait, if store is not found ([ac9d625](https://github.com/shopware/shopware-operator/commit/ac9d6258a5ecfe67ccc5ec7383fed31b9dea5f39))
* add StoreDebugInstance to allow debugging outside of operator m… ([631937b](https://github.com/shopware/shopware-operator/commit/631937b76d1d032058cc3625d8d6be93f5666bbd))
* add StoreDebugInstance to allow debugging outside of operator managed deployment ([2a03772](https://github.com/shopware/shopware-operator/commit/2a03772fd543b389931e041d96664f0daf0c90da))
* add storedebuginstance to e2e test ([0f2ef95](https://github.com/shopware/shopware-operator/commit/0f2ef959887f139c07a222ee1138b02b5aada6c3))
* add structured logging ([7bb4762](https://github.com/shopware/shopware-operator/commit/7bb4762d944105ccb11d3a4aa7a75b4d86a5fe43))
* add structured logging ([613be32](https://github.com/shopware/shopware-operator/commit/613be32a042c05d38d723236f3af0b6914b2b369))
* add tag to snapshots when uploading to S3 ([#144](https://github.com/shopware/shopware-operator/issues/144)) ([141006f](https://github.com/shopware/shopware-operator/commit/141006fb5392eb18a9d619f80299bc64d9af3d5f))
* add tags and use ephemeral volumes for snapshot archives ([#183](https://github.com/shopware/shopware-operator/issues/183)) ([ed65364](https://github.com/shopware/shopware-operator/commit/ed65364f9a685a3d5ed47b7de98b4225dd337b05))
* add test ([cbbc4a5](https://github.com/shopware/shopware-operator/commit/cbbc4a5716cfe5c6facc3b809baeccf44d10a45e))
* add test for resource isolation ([de0379b](https://github.com/shopware/shopware-operator/commit/de0379b1d7166bf55a52cb11de26001a62505748))
* add tests ([25a4927](https://github.com/shopware/shopware-operator/commit/25a4927b1fd5f02ae6175e2065f04231d90f9c70))
* add the possibility to overwrite the cache with the operator ([76135a4](https://github.com/shopware/shopware-operator/commit/76135a44ffd2113c3b4a86c7a9e5fff80e323115))
* add the possibility to overwrite the cache with the operator ([995c531](https://github.com/shopware/shopware-operator/commit/995c5310e6d42fa845032241682055e4dc361ecb))
* Added pod labels configuration ([5ddb7e5](https://github.com/shopware/shopware-operator/commit/5ddb7e5ba10af30ce4d8ccb7a7580dbb1e1f4589))
* Added pod labels configuration ([0097065](https://github.com/shopware/shopware-operator/commit/0097065a20b54e765e894f4b7def286a310d29c2))
* adding more tests ([cc37732](https://github.com/shopware/shopware-operator/commit/cc37732fbd9580169bc65a5f747c276b724985ee))
* allow custom images in debug instance with conditional store status check ([9a97d43](https://github.com/shopware/shopware-operator/commit/9a97d43cac70ffbb99d335d840f481c56b224eda))
* change logStructured to true ([798bce4](https://github.com/shopware/shopware-operator/commit/798bce4e0530b4e81a8d677912a06f8a257d39a0))
* change release pipeline for release please ([ee7e329](https://github.com/shopware/shopware-operator/commit/ee7e329c0c57f44ffd4002f89a2a1aa7208c26a1))
* check if memory is 0 befor calculating ([51423a5](https://github.com/shopware/shopware-operator/commit/51423a5c18267fc689eb05a3a7a6de38ccfa3703))
* cleanup done exec / debug CR after graceperiod ([4935fa3](https://github.com/shopware/shopware-operator/commit/4935fa356e5a0043e556a96bcb72eb08c5b3a2e0))
* cleanup done exec / debug CR after graceperiod ([c411bc2](https://github.com/shopware/shopware-operator/commit/c411bc2d179d10b3ef5221a68647fb89fd0f0302))
* delete jobs also on errors ([7218ee7](https://github.com/shopware/shopware-operator/commit/7218ee7b6b4cefd098b7f3393a47c0c24012c05e))
* delete jobs also on errors ([1e29144](https://github.com/shopware/shopware-operator/commit/1e29144ed05d4d695eef42c6819b2908c6b50ce7))
* distinguish betwen env's ([9b701d2](https://github.com/shopware/shopware-operator/commit/9b701d2bf197a7b0c1d435f835d7e62b11188c49))
* enable hostRef for database host ([c7dc075](https://github.com/shopware/shopware-operator/commit/c7dc0753506432eb71b7ae7de2736af3ea94cb2b))
* enable hostRef for database host ([d7b77f8](https://github.com/shopware/shopware-operator/commit/d7b77f8223179f46759e02c427487f2e98112d01))
* ensure generated pods use restricted security defaults ([965475a](https://github.com/shopware/shopware-operator/commit/965475a61f8b7105ec7069b43e70eb18540ef39a))
* finish first itteration commands ([642d65a](https://github.com/shopware/shopware-operator/commit/642d65a6ade0ee178ba0d8ceac3911f9be4f01a2))
* harden pod security ([800393d](https://github.com/shopware/shopware-operator/commit/800393d12fb19224e2c61d2ca161fb781edd4b16))
* harden pod security ([575d171](https://github.com/shopware/shopware-operator/commit/575d17136be14eaf94715ad76db4e2fc2f88c0b2))
* make tls certificate optional ([487d426](https://github.com/shopware/shopware-operator/commit/487d4265d890a74842c0954c3493cee3ec9db91e))
* make tls certificate optional ([3e43f44](https://github.com/shopware/shopware-operator/commit/3e43f44bcc4473e029a6c3c446adfc1de64f6d81))
* on master make a snapshot for testing ([1a66bf1](https://github.com/shopware/shopware-operator/commit/1a66bf1bfecf1243ca9263f4db9895965ff5186c))
* only install crds ([654635e](https://github.com/shopware/shopware-operator/commit/654635ed0fa7b95d7d634bbd0b0dd280ff701998))
* only install crds ([1086a58](https://github.com/shopware/shopware-operator/commit/1086a585b1c26b4bfa1343d19e62d88f3df4d8ac))
* remove disclaimer for 1.0 ([e959a71](https://github.com/shopware/shopware-operator/commit/e959a71b1f6573f87f22ace35c7c4f8c0ed851a3))
* remove websocket, not implemented yet ([c8c7a49](https://github.com/shopware/shopware-operator/commit/c8c7a49a47c690e8493972b69a9fd1bccc8e6ca8))
* revoke usage data consent ([83753df](https://github.com/shopware/shopware-operator/commit/83753dfb52d7e56986ac5fd58da783b0837aceb4))
* toggle service links in deployments ([aa2bdfc](https://github.com/shopware/shopware-operator/commit/aa2bdfc0c577659472bbbb7f3c8d7bec21fedaa2))
* toggle service links in deployments ([bd4086f](https://github.com/shopware/shopware-operator/commit/bd4086fca1161947328032cd5d2da09599ba3f2d))
* use config file ([b6be61f](https://github.com/shopware/shopware-operator/commit/b6be61f3d9dd51c2bd2f6a7196bb713c7b89b269))
* Use global sa and container as overwrite ([367f89a](https://github.com/shopware/shopware-operator/commit/367f89a3887210a5f88b90c42049d0d246f658fd))
* Use global sa and container as overwrite ([b030d99](https://github.com/shopware/shopware-operator/commit/b030d99c34cb5c200c0937a6800861ab5d801738))
* use private runners ([9d1a4ea](https://github.com/shopware/shopware-operator/commit/9d1a4ea3174428b751fd701fb1f7fc4dcd9f6f6a))
* use private runners ([21ef980](https://github.com/shopware/shopware-operator/commit/21ef980ab6d1cad4beb5431c6aa98c85174253f7))
* use setupscript instead of hooks ([a9a463b](https://github.com/shopware/shopware-operator/commit/a9a463bc557835ff7ddd21ee4dfbbf88c427cf72))
* use zap logger ([b089dc4](https://github.com/shopware/shopware-operator/commit/b089dc4f6654eb1a684801517fb5eea4c087f9cf))
* use zap logger ([ad64050](https://github.com/shopware/shopware-operator/commit/ad64050d423f4c1e6b77199c18e7a6b5997d550e))


### Bug Fixes

* add 10 seconds for timing on job checks ([9110ea6](https://github.com/shopware/shopware-operator/commit/9110ea632bb72d9d8041acc2af62d5f967e4016f))
* add 10 seconds for timing on job checks ([0390b48](https://github.com/shopware/shopware-operator/commit/0390b48be58658311fd5277e19414a9f20a2493c))
* add deep copy for ScheduledTaskContainer in StoreSpec ([a2d8b78](https://github.com/shopware/shopware-operator/commit/a2d8b78fcd247f7259973f1dae0c40a07b360d9f))
* add missing labels for helm ([54d7282](https://github.com/shopware/shopware-operator/commit/54d72826f98f734acd2400339af900c045d1148a))
* add security context also to init containers ([ed9e863](https://github.com/shopware/shopware-operator/commit/ed9e863f966af138a7c2a10bba3d8a1a56aed3f0))
* better error handling for setup/migration hooks ([02ac2cf](https://github.com/shopware/shopware-operator/commit/02ac2cfd3639901057ef3fa91d4b15df8ea752bf))
* change pdb per deployment use max unavailable ([ee090fe](https://github.com/shopware/shopware-operator/commit/ee090fe98ff7d759ac29b862461bc7e5a1d8a914))
* change pdb per deployment use max unavailable ([107c872](https://github.com/shopware/shopware-operator/commit/107c872dd898d7a96aeb7607666f848c520c87c6))
* check err when setup or migrations are deleted ([2cf47c1](https://github.com/shopware/shopware-operator/commit/2cf47c17dd1d92faa0316a5297f5c5d6ba84c884))
* check err when setup or migrations are deleted ([9514fcf](https://github.com/shopware/shopware-operator/commit/9514fcf013f842926db90b050aad5bfc3728ea1e))
* cleanup for Makefile ([95f3a23](https://github.com/shopware/shopware-operator/commit/95f3a233c11335a4853146240edb620afc13eb59))
* code review changes ([8f3f7a6](https://github.com/shopware/shopware-operator/commit/8f3f7a6ead1dc958ee7e13aa61cc23caac3bdef5))
* container name matching ([c5246b1](https://github.com/shopware/shopware-operator/commit/c5246b1d251ab196932af78703d30b57b2230100))
* container name matching ([661fc08](https://github.com/shopware/shopware-operator/commit/661fc08d8145fd2cc107fbca3f4170df960d9250))
* container name matching ([005af60](https://github.com/shopware/shopware-operator/commit/005af60d112571c9e17232f8fc27448779344394))
* controler ([2c3d88d](https://github.com/shopware/shopware-operator/commit/2c3d88d56deec0670cf58234b8974d6c707571fb))
* creating snapshots of S3 objects ([#164](https://github.com/shopware/shopware-operator/issues/164)) ([2d4b54b](https://github.com/shopware/shopware-operator/commit/2d4b54bd9e335b09ed9cf7d3a3e15cc864266d66))
* currency default ([4edbd3f](https://github.com/shopware/shopware-operator/commit/4edbd3f45005718cc86a9e06de7116d2398a94ee))
* currency default ([c8a9a75](https://github.com/shopware/shopware-operator/commit/c8a9a759dfd06083ac70c3940db4635c69d37434))
* database and s3 connection check ([ac40852](https://github.com/shopware/shopware-operator/commit/ac4085293b896a373fad8ef123eaf7890ced4125))
* database and s3 connection check ([9961373](https://github.com/shopware/shopware-operator/commit/99613732514ac04e96a140cf471b68a44e139efa))
* database connection test if secret is used ([d6bf4e1](https://github.com/shopware/shopware-operator/commit/d6bf4e1a0af930b8664701c76c1c31737cca409f))
* deadlock from errors and add labels from CRD ([#159](https://github.com/shopware/shopware-operator/issues/159)) ([ee591b2](https://github.com/shopware/shopware-operator/commit/ee591b2dea4ff46d75da4c1984f00b766a8344f3))
* do not create headless services ([61ea3bc](https://github.com/shopware/shopware-operator/commit/61ea3bc7cb1a4133c57eb94d800694ebcacb67c3))
* do not create headless services ([50372c9](https://github.com/shopware/shopware-operator/commit/50372c92bede4761ba25ed8f12eed574b98aabe1))
* don't error if pod already deleted ([3697845](https://github.com/shopware/shopware-operator/commit/36978458f0e0b49660af19eb1b382812da508ab4))
* don't error if pod already deleted ([dc7bec4](https://github.com/shopware/shopware-operator/commit/dc7bec4c88f1fa289e28274e36e94f1b016a8c9e))
* drop store.Name from SnapshotJobName ([3dc96d0](https://github.com/shopware/shopware-operator/commit/3dc96d072c66bf8edd3162da1eb9e0bd1cb5538d))
* endless loop with foreground finalizer ([1ad58e9](https://github.com/shopware/shopware-operator/commit/1ad58e91417016689d364c89bb4df6a59c10eaf5))
* endless loop with foreground finalizer ([d67d842](https://github.com/shopware/shopware-operator/commit/d67d842b467001a7d9fd69720957dcaabe4878fd))
* endless reconcile for deleted shops ([fe1fe12](https://github.com/shopware/shopware-operator/commit/fe1fe12621bbd86cde8cefe47e0aadf78d6db5bd))
* endless reconcile for deleted shops ([6757862](https://github.com/shopware/shopware-operator/commit/6757862b0ce45d84e27ecbbae8bb1cd81fe2986a))
* enhance ContainerSpec with pruning and validation annotations ([56cbb44](https://github.com/shopware/shopware-operator/commit/56cbb44fb6dc00ce683aee8714f2d6535d1899cc))
* ensure httproute and ingress created before fastly secret ([4ee85c9](https://github.com/shopware/shopware-operator/commit/4ee85c9eaf425e52c19f7d6ed22a8e2fe82c2c12))
* ensure httproute and ingress created before fastly secret ([edd4b82](https://github.com/shopware/shopware-operator/commit/edd4b8218bef915b19bc74e7cd20472c33e9861c))
* env overwrite ([56fba67](https://github.com/shopware/shopware-operator/commit/56fba67be9d5659ff74b1db2479908aa9d042749))
* env overwrite ([128ca91](https://github.com/shopware/shopware-operator/commit/128ca91ce68efd6271c7e5bdaf0a16fe8aa400f3))
* env util ([b428f65](https://github.com/shopware/shopware-operator/commit/b428f653290ab28450f4f671a2e6caa2f0fe1405))
* event recording ([#150](https://github.com/shopware/shopware-operator/issues/150)) ([d30c0fb](https://github.com/shopware/shopware-operator/commit/d30c0fb63d7602ecff999be32fde9fa18fdb5a41))
* fix labels management for scheduled_task ([0681e2a](https://github.com/shopware/shopware-operator/commit/0681e2a8ddf1e2089287be0264e1c43402f34cfb))
* fix labels management for scheduled_task ([128aa92](https://github.com/shopware/shopware-operator/commit/128aa9206129b911610f9be7fa4fc6c294756a6f))
* gateway patching ([66940a3](https://github.com/shopware/shopware-operator/commit/66940a3d9d1edcf4c5fb619270f03f51896929ed))
* give mysqlsh a writable home dir ([#203](https://github.com/shopware/shopware-operator/issues/203)) ([c80e29d](https://github.com/shopware/shopware-operator/commit/c80e29d85495e30439c9003ef68c4756d212ddde))
* golangci lint ([9d595bf](https://github.com/shopware/shopware-operator/commit/9d595bf6ef3cbc8aa1f4d3cce2d59dc8822d372d))
* goreleaser deprecation ([2755423](https://github.com/shopware/shopware-operator/commit/2755423d7af6820234545bd12f9896465d83ebbe))
* hard coded helm generator ([4edb916](https://github.com/shopware/shopware-operator/commit/4edb916af98cd89884c7c74bb0605d4b87cfd042))
* hooks for setup and migration command ([a7c0e61](https://github.com/shopware/shopware-operator/commit/a7c0e618703d1800e37c26627275c61ddd1a305d))
* hooks for setup and migration command ([904e2e1](https://github.com/shopware/shopware-operator/commit/904e2e1e13ad97d803118871558393fc93bbfb43))
* issue with empty PHP_SESSION_SAVE_PATH for deployment-helper ([6dcb1e3](https://github.com/shopware/shopware-operator/commit/6dcb1e37dc3705e03580fb1e69c2858317dcf04a))
* issue with empty PHP_SESSION_SAVE_PATH for deployment-helper ([48eb23e](https://github.com/shopware/shopware-operator/commit/48eb23eba797c26708d84a71057fc6ccfd9f306e))
* issue with error handling on deploymentCondition ([63e7397](https://github.com/shopware/shopware-operator/commit/63e7397eaa88df8a548b6efb5a91a38aec573337))
* issue with setting annotations and labels ([8a49fe2](https://github.com/shopware/shopware-operator/commit/8a49fe279ec6766e9527f0aa2c357af33064ce96))
* issue with store state when on setup or other states ([fc6d240](https://github.com/shopware/shopware-operator/commit/fc6d2408e2a38c587c71358ec27be0a37ae3161d))
* issue with store state when on setup or other states ([a01ba3b](https://github.com/shopware/shopware-operator/commit/a01ba3b2ec7df3b067dff739f22338d46121d2c3))
* issue with store status ([a0e6aa7](https://github.com/shopware/shopware-operator/commit/a0e6aa75028a21898900e562622a31635f5fe7bf))
* job deletion moved to ready state ([7714515](https://github.com/shopware/shopware-operator/commit/7714515b7c74d05de1dad8c01229b14b35501ccf))
* job deletion moved to ready state ([e690ab6](https://github.com/shopware/shopware-operator/commit/e690ab6df57ebc52a2f7c2faab5b5ed5f06980d9))
* job fallback for checking ([eea9125](https://github.com/shopware/shopware-operator/commit/eea9125391cbdde33850df270ad8dcc1f74f66ba))
* label name does not match regex ([f3c05ed](https://github.com/shopware/shopware-operator/commit/f3c05edd1ecf902d45f0fa3028eafc2e0a6d8ffd))
* label of snapshot type ([3bc5f23](https://github.com/shopware/shopware-operator/commit/3bc5f23a81aef6a9d1c6c4ed3329d1597fa899ab))
* lable overwrite ([df78629](https://github.com/shopware/shopware-operator/commit/df7862914c0b1dcbb9782eae3dbf3813ddfb11b4))
* lint pipeline ([a19809f](https://github.com/shopware/shopware-operator/commit/a19809f3ec3147a1c4328ede9c98c6a9f0bfca94))
* linter issues ([7ab8f9d](https://github.com/shopware/shopware-operator/commit/7ab8f9de2ddbdc35573cd45db403c1d808c3fbcb))
* logger wrong function usage ([b79f8a5](https://github.com/shopware/shopware-operator/commit/b79f8a535e085ec99ef3760408f75a729e918999))
* make hook after and before optional ([31e8361](https://github.com/shopware/shopware-operator/commit/31e83611023a749ea689ffccd3062e8b3bd3e869))
* make hook after and before optional ([56761c6](https://github.com/shopware/shopware-operator/commit/56761c66624a8d655b79bcdf6382fc07867ef1df))
* make terminationGracePeriod optional ([ef83c12](https://github.com/shopware/shopware-operator/commit/ef83c12f2ff4cebc0db9c2695fadef8a5390a159))
* Makefile using nats in develop mode ([c00b08e](https://github.com/shopware/shopware-operator/commit/c00b08ef92774a5ca38f4f0d043626f611a55da8))
* merge issues ([1804f0d](https://github.com/shopware/shopware-operator/commit/1804f0df86789c41f9f20a4c27b9672e852ee52d))
* migration name ([5da0da8](https://github.com/shopware/shopware-operator/commit/5da0da802ae03d2a0f21d9f3e9fda4a69a5c8eff))
* migration was checking for wrong container ([e6dda55](https://github.com/shopware/shopware-operator/commit/e6dda556e3ae3bb5d68fe77a7c1d2650bef38886))
* migration was checking for wrong container ([d2d1703](https://github.com/shopware/shopware-operator/commit/d2d1703701917719997a183c7cef55aa387f3504))
* missing annotation fields ([0754021](https://github.com/shopware/shopware-operator/commit/075402165950674a538cb4720c5765b0dac566cc))
* missing deepcopy function ([2520d49](https://github.com/shopware/shopware-operator/commit/2520d495bf2d1d7112d2bce4924f5d48900fc47a))
* missing ingress check ([5299229](https://github.com/shopware/shopware-operator/commit/5299229b6295c3392b2ad080e782c665e30fa1c4))
* missing license files ([39a5cb4](https://github.com/shopware/shopware-operator/commit/39a5cb436fa83310b18210119f7bb81e463adf37))
* missing license files ([d17dbf2](https://github.com/shopware/shopware-operator/commit/d17dbf234107c4fd1a840ffc46a8942c8965c466))
* missing patch rights for cronjobs ([a36af6d](https://github.com/shopware/shopware-operator/commit/a36af6d7307f2a042f0d27f1f3c5a9cb8c6e6804))
* missing policies ([2a36105](https://github.com/shopware/shopware-operator/commit/2a36105c5609ad987801bb0435beadc3ddb4da8b))
* missing release please config ([ce5ebac](https://github.com/shopware/shopware-operator/commit/ce5ebacabade2a8d05769444c2093384ec912e55))
* missing release please config ([3e829f1](https://github.com/shopware/shopware-operator/commit/3e829f16502dd9c47cd5559238506dd810a690a4))
* missing resources for migration job ([59afbc0](https://github.com/shopware/shopware-operator/commit/59afbc060c59fbb78099340bb6a2d4896a178ab5))
* missing vm for jobs ([ec2c855](https://github.com/shopware/shopware-operator/commit/ec2c855446d729556a2018583b56f8c88c22a396))
* missing vm for jobs ([3584996](https://github.com/shopware/shopware-operator/commit/3584996eed8c93d33ed3f7199dfd9315fed5007f))
* multiple container job check ([d885fa1](https://github.com/shopware/shopware-operator/commit/d885fa10cc31422ab898c5d4ecda33a1093237b0))
* mysql ops and pipe stderr ([#154](https://github.com/shopware/shopware-operator/issues/154)) ([ec865e9](https://github.com/shopware/shopware-operator/commit/ec865e93deb427e7070b175bf72cf4ae5f3a3275))
* naming and create proper helm chart with namespace ([913277a](https://github.com/shopware/shopware-operator/commit/913277af27015693d3caa36df24caac265ca0a1d))
* operator-sdk rename manager to main ([51190dc](https://github.com/shopware/shopware-operator/commit/51190dcdcce90fb995992d8c58c5124115b5ced1))
* owner reference in k8s util ([6e86309](https://github.com/shopware/shopware-operator/commit/6e863099dc9305d6467119057516fd865c74b483))
* panic when logger is nil ([#147](https://github.com/shopware/shopware-operator/issues/147)) ([e3ad4ac](https://github.com/shopware/shopware-operator/commit/e3ad4aca54e6a89762ee0618f119c354b4f2657c))
* pin SHA for Github actions ([#201](https://github.com/shopware/shopware-operator/issues/201)) ([96697bd](https://github.com/shopware/shopware-operator/commit/96697bdd5114056bc0f4c9674d1f5dcf27c749cd))
* pipeline push snapshot ([e8c129b](https://github.com/shopware/shopware-operator/commit/e8c129ba5cd8f749f8fc3fd6b941ea018e0ebe9b))
* rbac generation ([468a856](https://github.com/shopware/shopware-operator/commit/468a856900ec9df234ee1a02e27c9c541a03613b))
* rbac kustomization ([a2c8c6d](https://github.com/shopware/shopware-operator/commit/a2c8c6dd177904b0dc8b959c88443b33e7afc843))
* reconcile every time cronJob ([495a8f2](https://github.com/shopware/shopware-operator/commit/495a8f2bd5e15129808122efaa3a81cf8e80a9df))
* reconcile on issue is now waiting 2 seconds ([7a3d221](https://github.com/shopware/shopware-operator/commit/7a3d221095eee644ada1620f0396d984d0d19415))
* redis sentinel support ([51c7c40](https://github.com/shopware/shopware-operator/commit/51c7c40e0b6ec90ea4417d86fa872c411e6cb983))
* redis sentinel support ([49afa06](https://github.com/shopware/shopware-operator/commit/49afa06a15f084f1f55533bcb31046fc845b6c84))
* release pipeline ([e9aec49](https://github.com/shopware/shopware-operator/commit/e9aec49ff5c5f4d3b3ebf33bc9de40c4260b5378))
* release pipeline ([663b316](https://github.com/shopware/shopware-operator/commit/663b3161a2a26c33f9cb654682399f3226ba2c83))
* release please ([3ce2318](https://github.com/shopware/shopware-operator/commit/3ce2318f011f082d49e21930242f96d3bc711721))
* release please ([07d56cb](https://github.com/shopware/shopware-operator/commit/07d56cb5eb7ee8c6bf8a8280ae40bdf80d3b22aa))
* remove build makefile dublicated entry ([afa4388](https://github.com/shopware/shopware-operator/commit/afa4388a65028ed9a5063fc23a2eb28b94e4308f))
* remove composer plugin loader as it makes problems ([93b9cc2](https://github.com/shopware/shopware-operator/commit/93b9cc2a72697ec2390b0d2edbb6065d26ca6493))
* remove composer plugin loader as it makes problems ([e981388](https://github.com/shopware/shopware-operator/commit/e9813889e916d260730f7199198b2def1b03a9d6))
* remove consumer name form MESSENGER_TRANSPORT_DSN ([6c6812a](https://github.com/shopware/shopware-operator/commit/6c6812a1e9c44da8f23582aa39c067c432b8129a))
* remove deletions of containers after job finishes ([b368cba](https://github.com/shopware/shopware-operator/commit/b368cbad349afbaf075d3f46dcff7975b6b5e19c))
* remove deletions of containers after job finishes ([55434e1](https://github.com/shopware/shopware-operator/commit/55434e15059836748ab69fb1354ef4becc51fe40))
* remove v3 for amd images ([fab6f72](https://github.com/shopware/shopware-operator/commit/fab6f728ac6e373c7b7849656ff945acf6b7b0cb))
* remove v3 for amd images ([343d09c](https://github.com/shopware/shopware-operator/commit/343d09c97993be1ea0856e45f0c2b824a646dc12))
* removed pdb label ([b3482a5](https://github.com/shopware/shopware-operator/commit/b3482a548ee1677bc9ac5447920b0c0af9dda331))
* rename default labels ([222b925](https://github.com/shopware/shopware-operator/commit/222b9253154190d622eac7d64aaf0489d4f407a6))
* rename labels to domain labels ([5055568](https://github.com/shopware/shopware-operator/commit/50555682789dce76c9bcfd7d9fa1f95b3578de29))
* respond to copilot review ([b46b0c3](https://github.com/shopware/shopware-operator/commit/b46b0c33d78ed7a1b974b2908e306714209834e0))
* run setup job with correct command ([64bcab6](https://github.com/shopware/shopware-operator/commit/64bcab6dc02965df08c8c863c117b03a7ff33d1a))
* run setup job with correct command ([c727587](https://github.com/shopware/shopware-operator/commit/c727587771911a12bcbbe0761ffff9fa793f40fc))
* set default image version for snapshot in crd ([43d3a05](https://github.com/shopware/shopware-operator/commit/43d3a057f350c360d4ed0a3d5aaaed8b65580021))
* skip check if irsa is used ([c0abf26](https://github.com/shopware/shopware-operator/commit/c0abf265a51a21228965e6c11ec2e79d28ff3446))
* snapshot backup: handle root folder ([#174](https://github.com/shopware/shopware-operator/issues/174)) ([4ddc2b6](https://github.com/shopware/shopware-operator/commit/4ddc2b6c2c6541e77613411be3b226211e7a4dab))
* snapshot cli: reduce memory footprint ([#179](https://github.com/shopware/shopware-operator/issues/179)) ([a513ca4](https://github.com/shopware/shopware-operator/commit/a513ca4258aad51a52ef4acab653c8cc4a122965))
* snapshot job name to avoid 63 char limit ([130ba7a](https://github.com/shopware/shopware-operator/commit/130ba7a6d457b513988d9f1be57e7b7c3e0fe901))
* snapshot resource limits and tweaks ([#181](https://github.com/shopware/shopware-operator/issues/181)) ([6bbdf14](https://github.com/shopware/shopware-operator/commit/6bbdf14840f7935cdbf78bbbea89672096a4ac92))
* stacktrace on ok error ([f6cd83f](https://github.com/shopware/shopware-operator/commit/f6cd83f25b36b4c4fb118d145180216506f2568f))
* third party license generation ([1d742b4](https://github.com/shopware/shopware-operator/commit/1d742b40ee5931bdf5aba9e35176bd9514420965))
* Timing checks on job completed ([eabbef4](https://github.com/shopware/shopware-operator/commit/eabbef45f397d24992982d615559c483289eec6b))
* Timing checks on job completed ([94ced95](https://github.com/shopware/shopware-operator/commit/94ced95b51d352b2f73fea14969539bd2cba10a2))
* trigger release ([1efa190](https://github.com/shopware/shopware-operator/commit/1efa19032bb4f5f19c4f8ca2590ddb7ca62d120a))
* trigger release ([916abe2](https://github.com/shopware/shopware-operator/commit/916abe2f899510771b206456861919ff60c463bb))
* type Component ([52cb202](https://github.com/shopware/shopware-operator/commit/52cb2022cada872c070c17013e83a2c7a0ae0620))
* type in rbac for snapshot resources ([905c933](https://github.com/shopware/shopware-operator/commit/905c9332fc4546b407f910b0d0adfc7519554a8c))
* typo ([294a881](https://github.com/shopware/shopware-operator/commit/294a8814320751be7985e853f4cd7fa651cc9f32))
* typo ([923fe41](https://github.com/shopware/shopware-operator/commit/923fe4158472c08d44055be955762709ce63fe03))
* typo ([b009819](https://github.com/shopware/shopware-operator/commit/b009819e949a8bbf7a0ae275c27d5f0973e2533a))
* typo ([6e6d7b7](https://github.com/shopware/shopware-operator/commit/6e6d7b7426aa8bea19cd295e342933af80ee3212))
* typo ([80f9d25](https://github.com/shopware/shopware-operator/commit/80f9d259c1b3a57ae78caca97fc033043ea621a0))
* typo redis issue ([1ac770e](https://github.com/shopware/shopware-operator/commit/1ac770e33712f61ac1a589d689ab6822fb7db8ba))
* typo redis issue ([f05ebaf](https://github.com/shopware/shopware-operator/commit/f05ebaf851a8d41dd69e91f7dd8fb6a3872ab465))
* unknown database error ([83a5f58](https://github.com/shopware/shopware-operator/commit/83a5f58ac8a54ee4228b2098a8f90073cad746a6))
* unknown database error ([a8b8c8a](https://github.com/shopware/shopware-operator/commit/a8b8c8afea4b1aab0032d3dfe5257d1f0e817ffb))
* uppercase json tag for scheduledTask ([6f804d9](https://github.com/shopware/shopware-operator/commit/6f804d98b26bd1dc632fb06be615099fe68f4d21))
* use correct annotations and labels ([28c3642](https://github.com/shopware/shopware-operator/commit/28c36422cbf4aededf89cad1073c7007c3d096f4))
* Use correct type on condition when error is returned ([7706877](https://github.com/shopware/shopware-operator/commit/770687747d1d6b1db6157d91b106f436e08f5552))
* use new service account in container spec ([189301c](https://github.com/shopware/shopware-operator/commit/189301c99c962403d1aa26440870c9acaa86c98d))
* use ready for status condition ([d559a0e](https://github.com/shopware/shopware-operator/commit/d559a0e429428def65efe091f103e1914d23fc36))
* use replace and create for crd ([9db6602](https://github.com/shopware/shopware-operator/commit/9db6602265ab4a3c7bf806a764acdbaadd431675))
* use util function in service selector ([8293733](https://github.com/shopware/shopware-operator/commit/8293733936321b75dbe90fd35245363a663087c5))
* use util function in service selector ([2301b2a](https://github.com/shopware/shopware-operator/commit/2301b2a16c312a697d4afc9b99eb4d4d529e5fc6))
* Use worker deployment when checking store state ([17ad73d](https://github.com/shopware/shopware-operator/commit/17ad73d7f483489e4c6a2030981b91477d724e65))
* Use worker deployment when checking store state ([ab23a2a](https://github.com/shopware/shopware-operator/commit/ab23a2a963226509b66b0c4a136ad87c95470c7a))
* using v1 for pdb and not v1beta ([a60f77f](https://github.com/shopware/shopware-operator/commit/a60f77fb9243092d01a6b0ae91d2a7acd8508be4))
* using wrong job struct on job recreate ([6e86e9a](https://github.com/shopware/shopware-operator/commit/6e86e9abc0beec2a5b0945fbe5d0ae3fe170fe7d))
* using wrong job struct on job recreate ([12056f7](https://github.com/shopware/shopware-operator/commit/12056f7a9532cbd56f26a62c7c2fca48e60353a5))
* Wrong check for unavailableReplicas ([4b31ec5](https://github.com/shopware/shopware-operator/commit/4b31ec5bd970b3bbf58a3fd717fa9af8df833d9c))
* wrong logger call ([b05d43d](https://github.com/shopware/shopware-operator/commit/b05d43dd2069b1e04270ba847ef7786d3d8dcd14))
* wrong redis host for worker ([3d36867](https://github.com/shopware/shopware-operator/commit/3d368674a9388916d51c8b1200aaa0e227b6b14c))
* wrong return code ([a52aeff](https://github.com/shopware/shopware-operator/commit/a52aeff96c53587f45fe37bcbceca13548ae1257))
* wrong usage of default ([16fee41](https://github.com/shopware/shopware-operator/commit/16fee416aa3be636f0bcc3d3df82d367412135ec))

## [1.1.1](https://github.com/shopware/shopware-operator/compare/v1.1.0...v1.1.1) (2026-06-09)


### Bug Fixes

* trigger release ([1efa190](https://github.com/shopware/shopware-operator/commit/1efa19032bb4f5f19c4f8ca2590ddb7ca62d120a))
* trigger release ([916abe2](https://github.com/shopware/shopware-operator/commit/916abe2f899510771b206456861919ff60c463bb))

## [1.1.0](https://github.com/shopware/shopware-operator/compare/v1.0.0...v1.1.0) (2026-06-09)


### Features

* add admin opensearch-admin-url ([a43d807](https://github.com/shopware/shopware-operator/commit/a43d807fc9665373ab142344c04ed8a29c664682))
* add admin opensearch-admin-url ([681a2c1](https://github.com/shopware/shopware-operator/commit/681a2c19125d49438ebdb43de59fc6993b9554ca))
* add crd skip for values.yaml ([cb43169](https://github.com/shopware/shopware-operator/commit/cb43169d617bc2e8daaf3f300061846649583961))
* add deployment status ([269a7f0](https://github.com/shopware/shopware-operator/commit/269a7f057721e281dbf7ab96799ca4fc545a8085))
* add deployment status ([a8a7c65](https://github.com/shopware/shopware-operator/commit/a8a7c65004213aa3e467a98414f70b925a283b76))
* add diffing log ([c439a79](https://github.com/shopware/shopware-operator/commit/c439a79cbb3638ac5431512639213cfb943aa350))
* add env util for copy environemt variables ([44dff69](https://github.com/shopware/shopware-operator/commit/44dff69bb40c119defe6fd1bb14f9d355ce38054))
* add error state for jobs ([bdb307f](https://github.com/shopware/shopware-operator/commit/bdb307fb5ee660f943897d4ddc4edaa2ef055685))
* add event publishing ([350aa2c](https://github.com/shopware/shopware-operator/commit/350aa2c3d9b95e07047a5775736d54495e6cf0e0))
* add event to operator ([f87fac5](https://github.com/shopware/shopware-operator/commit/f87fac53e1fca73635a0b62eeae244665228fabd))
* add examples ([3d676c3](https://github.com/shopware/shopware-operator/commit/3d676c344e884dc016e47abf50af038d7ed178b5))
* add fastly to api ([3ab2988](https://github.com/shopware/shopware-operator/commit/3ab298813dccb828f7d4b35b1ed37a28827832e0))
* add gateway support ([cba8798](https://github.com/shopware/shopware-operator/commit/cba8798debc417708775d030f0fe6593b448bfa8))
* add gen file to ignore ([b4671f9](https://github.com/shopware/shopware-operator/commit/b4671f96f59dcda1e60e0bef058dc86d0232a802))
* add go test ([4b5ed90](https://github.com/shopware/shopware-operator/commit/4b5ed90ab7fd16d40cbf06c964cb1debe6ccd1f0))
* add helm nats configuration ([2aad8d9](https://github.com/shopware/shopware-operator/commit/2aad8d93cc81cabc422a35bbade9504c8cfa27fa))
* add helm tests ([cb1a434](https://github.com/shopware/shopware-operator/commit/cb1a434916d438a7c4f8db1153139e340142f78e))
* add helm tests ([ea41099](https://github.com/shopware/shopware-operator/commit/ea41099b7e7c359d63711d084cd2ad5fa1702a44))
* Add InitContainers field to ContainerSpec ([64c9c99](https://github.com/shopware/shopware-operator/commit/64c9c991c1cddb0e60e3ec828b7fbfef16068483))
* Add InitContainers field to ContainerSpec and update SetupJob function ([e343504](https://github.com/shopware/shopware-operator/commit/e343504ff02e23f294551b70beda55c49994be5c))
* add MESSENGER_CONSUMER_NAME env var ([42e5197](https://github.com/shopware/shopware-operator/commit/42e5197bae8220a4477891ee8169676b5bd7862e))
* add more logs for when we get triggered from external resources ([54cb5f6](https://github.com/shopware/shopware-operator/commit/54cb5f6d3410d2ac4bf7306d06251d482181649b))
* add more logs to object change ([d28acdd](https://github.com/shopware/shopware-operator/commit/d28acdd5a8a1dbd406c1617832aecf530d338d68))
* add more visibility for deployment updates ([dbd8482](https://github.com/shopware/shopware-operator/commit/dbd84826b8e0e3a35699bdf0378152100985b83f))
* add multiple hosts option ([e96181f](https://github.com/shopware/shopware-operator/commit/e96181f72e28763f7b0d19f5d437eec47a3dfb55))
* add multiple hosts to ingess ([9f53096](https://github.com/shopware/shopware-operator/commit/9f53096556f2fd45459a9cf7d51312656ab06b18))
* add namespace to gateway ([2b032b3](https://github.com/shopware/shopware-operator/commit/2b032b39ae6fc9c050475288672c00042759aa39))
* add new env for persistent database connection ([f147796](https://github.com/shopware/shopware-operator/commit/f14779681463ed3ec4f934d427ad8a292333823b))
* add opensearch ([480d30b](https://github.com/shopware/shopware-operator/commit/480d30bda16b05098a460ad8b328ae325f391cba))
* add opensearch ([eb69ee1](https://github.com/shopware/shopware-operator/commit/eb69ee1daf9d567e5b04ad2b6e9688c827f944b4))
* add options for database connection string ([ae71dcf](https://github.com/shopware/shopware-operator/commit/ae71dcfa7dca7be4ddef5b288ae1d2f2b2367de1))
* add overwriting container spec for deployment and job ([8313525](https://github.com/shopware/shopware-operator/commit/83135256b6bb1017852818c7cb076df4aba028d9))
* add pdb ([dbe99e3](https://github.com/shopware/shopware-operator/commit/dbe99e3ba9de9ee427166a1ed15c132fee812aa8))
* add possibility to disable job deletion ([89bf3dc](https://github.com/shopware/shopware-operator/commit/89bf3dc2b85fcfa024f47484d25b5af14ade49b5))
* add possibility to disable job deletion ([422d740](https://github.com/shopware/shopware-operator/commit/422d7408b35db8ef76fb680704397f4522a92487))
* add predicate for updates on reconcile ([6a99ae5](https://github.com/shopware/shopware-operator/commit/6a99ae556cd9388d84bde8e6c0eceaba4a14fe2c))
* add scheduled task ([ff1ea24](https://github.com/shopware/shopware-operator/commit/ff1ea24aaca0fc9ea4400d17c14f8b627e54384a))
* add scheduled task ([4c92cb6](https://github.com/shopware/shopware-operator/commit/4c92cb6fd9879e73954982d39179c692a9719583))
* add section to gateway ([faf6493](https://github.com/shopware/shopware-operator/commit/faf6493b4b7d6b030322ba49a8da8bfa947bf839))
* add snapshot resources ([a22cf1f](https://github.com/shopware/shopware-operator/commit/a22cf1f4fb9bc8ace6ee5857361ea40dfc056884))
* add snapshot resources ([3477cdf](https://github.com/shopware/shopware-operator/commit/3477cdf93faa3074fa9c8396e301956c03f9cd9b))
* add ssl mode ([d68beeb](https://github.com/shopware/shopware-operator/commit/d68beebccb76520c9a331f3148b53998611acfad))
* add state wait, if store is not found ([ac9d625](https://github.com/shopware/shopware-operator/commit/ac9d6258a5ecfe67ccc5ec7383fed31b9dea5f39))
* add StoreDebugInstance to allow debugging outside of operator m… ([631937b](https://github.com/shopware/shopware-operator/commit/631937b76d1d032058cc3625d8d6be93f5666bbd))
* add StoreDebugInstance to allow debugging outside of operator managed deployment ([2a03772](https://github.com/shopware/shopware-operator/commit/2a03772fd543b389931e041d96664f0daf0c90da))
* add storedebuginstance to e2e test ([0f2ef95](https://github.com/shopware/shopware-operator/commit/0f2ef959887f139c07a222ee1138b02b5aada6c3))
* add structured logging ([7bb4762](https://github.com/shopware/shopware-operator/commit/7bb4762d944105ccb11d3a4aa7a75b4d86a5fe43))
* add structured logging ([613be32](https://github.com/shopware/shopware-operator/commit/613be32a042c05d38d723236f3af0b6914b2b369))
* add tag to snapshots when uploading to S3 ([#144](https://github.com/shopware/shopware-operator/issues/144)) ([141006f](https://github.com/shopware/shopware-operator/commit/141006fb5392eb18a9d619f80299bc64d9af3d5f))
* add tags and use ephemeral volumes for snapshot archives ([#183](https://github.com/shopware/shopware-operator/issues/183)) ([ed65364](https://github.com/shopware/shopware-operator/commit/ed65364f9a685a3d5ed47b7de98b4225dd337b05))
* add test ([cbbc4a5](https://github.com/shopware/shopware-operator/commit/cbbc4a5716cfe5c6facc3b809baeccf44d10a45e))
* add test for resource isolation ([de0379b](https://github.com/shopware/shopware-operator/commit/de0379b1d7166bf55a52cb11de26001a62505748))
* add tests ([25a4927](https://github.com/shopware/shopware-operator/commit/25a4927b1fd5f02ae6175e2065f04231d90f9c70))
* add the possibility to overwrite the cache with the operator ([76135a4](https://github.com/shopware/shopware-operator/commit/76135a44ffd2113c3b4a86c7a9e5fff80e323115))
* add the possibility to overwrite the cache with the operator ([995c531](https://github.com/shopware/shopware-operator/commit/995c5310e6d42fa845032241682055e4dc361ecb))
* Added pod labels configuration ([5ddb7e5](https://github.com/shopware/shopware-operator/commit/5ddb7e5ba10af30ce4d8ccb7a7580dbb1e1f4589))
* Added pod labels configuration ([0097065](https://github.com/shopware/shopware-operator/commit/0097065a20b54e765e894f4b7def286a310d29c2))
* adding more tests ([cc37732](https://github.com/shopware/shopware-operator/commit/cc37732fbd9580169bc65a5f747c276b724985ee))
* allow custom images in debug instance with conditional store status check ([9a97d43](https://github.com/shopware/shopware-operator/commit/9a97d43cac70ffbb99d335d840f481c56b224eda))
* change logStructured to true ([798bce4](https://github.com/shopware/shopware-operator/commit/798bce4e0530b4e81a8d677912a06f8a257d39a0))
* change release pipeline for release please ([ee7e329](https://github.com/shopware/shopware-operator/commit/ee7e329c0c57f44ffd4002f89a2a1aa7208c26a1))
* check if memory is 0 befor calculating ([51423a5](https://github.com/shopware/shopware-operator/commit/51423a5c18267fc689eb05a3a7a6de38ccfa3703))
* cleanup done exec / debug CR after graceperiod ([4935fa3](https://github.com/shopware/shopware-operator/commit/4935fa356e5a0043e556a96bcb72eb08c5b3a2e0))
* cleanup done exec / debug CR after graceperiod ([c411bc2](https://github.com/shopware/shopware-operator/commit/c411bc2d179d10b3ef5221a68647fb89fd0f0302))
* delete jobs also on errors ([7218ee7](https://github.com/shopware/shopware-operator/commit/7218ee7b6b4cefd098b7f3393a47c0c24012c05e))
* delete jobs also on errors ([1e29144](https://github.com/shopware/shopware-operator/commit/1e29144ed05d4d695eef42c6819b2908c6b50ce7))
* distinguish betwen env's ([9b701d2](https://github.com/shopware/shopware-operator/commit/9b701d2bf197a7b0c1d435f835d7e62b11188c49))
* enable hostRef for database host ([c7dc075](https://github.com/shopware/shopware-operator/commit/c7dc0753506432eb71b7ae7de2736af3ea94cb2b))
* enable hostRef for database host ([d7b77f8](https://github.com/shopware/shopware-operator/commit/d7b77f8223179f46759e02c427487f2e98112d01))
* ensure generated pods use restricted security defaults ([965475a](https://github.com/shopware/shopware-operator/commit/965475a61f8b7105ec7069b43e70eb18540ef39a))
* finish first itteration commands ([642d65a](https://github.com/shopware/shopware-operator/commit/642d65a6ade0ee178ba0d8ceac3911f9be4f01a2))
* harden pod security ([800393d](https://github.com/shopware/shopware-operator/commit/800393d12fb19224e2c61d2ca161fb781edd4b16))
* harden pod security ([575d171](https://github.com/shopware/shopware-operator/commit/575d17136be14eaf94715ad76db4e2fc2f88c0b2))
* make tls certificate optional ([487d426](https://github.com/shopware/shopware-operator/commit/487d4265d890a74842c0954c3493cee3ec9db91e))
* make tls certificate optional ([3e43f44](https://github.com/shopware/shopware-operator/commit/3e43f44bcc4473e029a6c3c446adfc1de64f6d81))
* on master make a snapshot for testing ([1a66bf1](https://github.com/shopware/shopware-operator/commit/1a66bf1bfecf1243ca9263f4db9895965ff5186c))
* only install crds ([654635e](https://github.com/shopware/shopware-operator/commit/654635ed0fa7b95d7d634bbd0b0dd280ff701998))
* only install crds ([1086a58](https://github.com/shopware/shopware-operator/commit/1086a585b1c26b4bfa1343d19e62d88f3df4d8ac))
* remove disclaimer for 1.0 ([e959a71](https://github.com/shopware/shopware-operator/commit/e959a71b1f6573f87f22ace35c7c4f8c0ed851a3))
* remove websocket, not implemented yet ([c8c7a49](https://github.com/shopware/shopware-operator/commit/c8c7a49a47c690e8493972b69a9fd1bccc8e6ca8))
* revoke usage data consent ([83753df](https://github.com/shopware/shopware-operator/commit/83753dfb52d7e56986ac5fd58da783b0837aceb4))
* toggle service links in deployments ([aa2bdfc](https://github.com/shopware/shopware-operator/commit/aa2bdfc0c577659472bbbb7f3c8d7bec21fedaa2))
* toggle service links in deployments ([bd4086f](https://github.com/shopware/shopware-operator/commit/bd4086fca1161947328032cd5d2da09599ba3f2d))
* use config file ([b6be61f](https://github.com/shopware/shopware-operator/commit/b6be61f3d9dd51c2bd2f6a7196bb713c7b89b269))
* Use global sa and container as overwrite ([367f89a](https://github.com/shopware/shopware-operator/commit/367f89a3887210a5f88b90c42049d0d246f658fd))
* Use global sa and container as overwrite ([b030d99](https://github.com/shopware/shopware-operator/commit/b030d99c34cb5c200c0937a6800861ab5d801738))
* use private runners ([9d1a4ea](https://github.com/shopware/shopware-operator/commit/9d1a4ea3174428b751fd701fb1f7fc4dcd9f6f6a))
* use private runners ([21ef980](https://github.com/shopware/shopware-operator/commit/21ef980ab6d1cad4beb5431c6aa98c85174253f7))
* use setupscript instead of hooks ([a9a463b](https://github.com/shopware/shopware-operator/commit/a9a463bc557835ff7ddd21ee4dfbbf88c427cf72))
* use zap logger ([b089dc4](https://github.com/shopware/shopware-operator/commit/b089dc4f6654eb1a684801517fb5eea4c087f9cf))
* use zap logger ([ad64050](https://github.com/shopware/shopware-operator/commit/ad64050d423f4c1e6b77199c18e7a6b5997d550e))


### Bug Fixes

* add 10 seconds for timing on job checks ([9110ea6](https://github.com/shopware/shopware-operator/commit/9110ea632bb72d9d8041acc2af62d5f967e4016f))
* add 10 seconds for timing on job checks ([0390b48](https://github.com/shopware/shopware-operator/commit/0390b48be58658311fd5277e19414a9f20a2493c))
* add deep copy for ScheduledTaskContainer in StoreSpec ([a2d8b78](https://github.com/shopware/shopware-operator/commit/a2d8b78fcd247f7259973f1dae0c40a07b360d9f))
* add missing labels for helm ([54d7282](https://github.com/shopware/shopware-operator/commit/54d72826f98f734acd2400339af900c045d1148a))
* add security context also to init containers ([ed9e863](https://github.com/shopware/shopware-operator/commit/ed9e863f966af138a7c2a10bba3d8a1a56aed3f0))
* better error handling for setup/migration hooks ([02ac2cf](https://github.com/shopware/shopware-operator/commit/02ac2cfd3639901057ef3fa91d4b15df8ea752bf))
* change pdb per deployment use max unavailable ([ee090fe](https://github.com/shopware/shopware-operator/commit/ee090fe98ff7d759ac29b862461bc7e5a1d8a914))
* change pdb per deployment use max unavailable ([107c872](https://github.com/shopware/shopware-operator/commit/107c872dd898d7a96aeb7607666f848c520c87c6))
* check err when setup or migrations are deleted ([2cf47c1](https://github.com/shopware/shopware-operator/commit/2cf47c17dd1d92faa0316a5297f5c5d6ba84c884))
* check err when setup or migrations are deleted ([9514fcf](https://github.com/shopware/shopware-operator/commit/9514fcf013f842926db90b050aad5bfc3728ea1e))
* cleanup for Makefile ([95f3a23](https://github.com/shopware/shopware-operator/commit/95f3a233c11335a4853146240edb620afc13eb59))
* code review changes ([8f3f7a6](https://github.com/shopware/shopware-operator/commit/8f3f7a6ead1dc958ee7e13aa61cc23caac3bdef5))
* container name matching ([c5246b1](https://github.com/shopware/shopware-operator/commit/c5246b1d251ab196932af78703d30b57b2230100))
* container name matching ([661fc08](https://github.com/shopware/shopware-operator/commit/661fc08d8145fd2cc107fbca3f4170df960d9250))
* container name matching ([005af60](https://github.com/shopware/shopware-operator/commit/005af60d112571c9e17232f8fc27448779344394))
* controler ([2c3d88d](https://github.com/shopware/shopware-operator/commit/2c3d88d56deec0670cf58234b8974d6c707571fb))
* creating snapshots of S3 objects ([#164](https://github.com/shopware/shopware-operator/issues/164)) ([2d4b54b](https://github.com/shopware/shopware-operator/commit/2d4b54bd9e335b09ed9cf7d3a3e15cc864266d66))
* currency default ([4edbd3f](https://github.com/shopware/shopware-operator/commit/4edbd3f45005718cc86a9e06de7116d2398a94ee))
* currency default ([c8a9a75](https://github.com/shopware/shopware-operator/commit/c8a9a759dfd06083ac70c3940db4635c69d37434))
* database and s3 connection check ([ac40852](https://github.com/shopware/shopware-operator/commit/ac4085293b896a373fad8ef123eaf7890ced4125))
* database and s3 connection check ([9961373](https://github.com/shopware/shopware-operator/commit/99613732514ac04e96a140cf471b68a44e139efa))
* database connection test if secret is used ([d6bf4e1](https://github.com/shopware/shopware-operator/commit/d6bf4e1a0af930b8664701c76c1c31737cca409f))
* deadlock from errors and add labels from CRD ([#159](https://github.com/shopware/shopware-operator/issues/159)) ([ee591b2](https://github.com/shopware/shopware-operator/commit/ee591b2dea4ff46d75da4c1984f00b766a8344f3))
* do not create headless services ([61ea3bc](https://github.com/shopware/shopware-operator/commit/61ea3bc7cb1a4133c57eb94d800694ebcacb67c3))
* do not create headless services ([50372c9](https://github.com/shopware/shopware-operator/commit/50372c92bede4761ba25ed8f12eed574b98aabe1))
* don't error if pod already deleted ([3697845](https://github.com/shopware/shopware-operator/commit/36978458f0e0b49660af19eb1b382812da508ab4))
* don't error if pod already deleted ([dc7bec4](https://github.com/shopware/shopware-operator/commit/dc7bec4c88f1fa289e28274e36e94f1b016a8c9e))
* drop store.Name from SnapshotJobName ([3dc96d0](https://github.com/shopware/shopware-operator/commit/3dc96d072c66bf8edd3162da1eb9e0bd1cb5538d))
* endless loop with foreground finalizer ([1ad58e9](https://github.com/shopware/shopware-operator/commit/1ad58e91417016689d364c89bb4df6a59c10eaf5))
* endless loop with foreground finalizer ([d67d842](https://github.com/shopware/shopware-operator/commit/d67d842b467001a7d9fd69720957dcaabe4878fd))
* endless reconcile for deleted shops ([fe1fe12](https://github.com/shopware/shopware-operator/commit/fe1fe12621bbd86cde8cefe47e0aadf78d6db5bd))
* endless reconcile for deleted shops ([6757862](https://github.com/shopware/shopware-operator/commit/6757862b0ce45d84e27ecbbae8bb1cd81fe2986a))
* enhance ContainerSpec with pruning and validation annotations ([56cbb44](https://github.com/shopware/shopware-operator/commit/56cbb44fb6dc00ce683aee8714f2d6535d1899cc))
* ensure httproute and ingress created before fastly secret ([4ee85c9](https://github.com/shopware/shopware-operator/commit/4ee85c9eaf425e52c19f7d6ed22a8e2fe82c2c12))
* ensure httproute and ingress created before fastly secret ([edd4b82](https://github.com/shopware/shopware-operator/commit/edd4b8218bef915b19bc74e7cd20472c33e9861c))
* env overwrite ([56fba67](https://github.com/shopware/shopware-operator/commit/56fba67be9d5659ff74b1db2479908aa9d042749))
* env overwrite ([128ca91](https://github.com/shopware/shopware-operator/commit/128ca91ce68efd6271c7e5bdaf0a16fe8aa400f3))
* env util ([b428f65](https://github.com/shopware/shopware-operator/commit/b428f653290ab28450f4f671a2e6caa2f0fe1405))
* event recording ([#150](https://github.com/shopware/shopware-operator/issues/150)) ([d30c0fb](https://github.com/shopware/shopware-operator/commit/d30c0fb63d7602ecff999be32fde9fa18fdb5a41))
* fix labels management for scheduled_task ([0681e2a](https://github.com/shopware/shopware-operator/commit/0681e2a8ddf1e2089287be0264e1c43402f34cfb))
* fix labels management for scheduled_task ([128aa92](https://github.com/shopware/shopware-operator/commit/128aa9206129b911610f9be7fa4fc6c294756a6f))
* gateway patching ([66940a3](https://github.com/shopware/shopware-operator/commit/66940a3d9d1edcf4c5fb619270f03f51896929ed))
* give mysqlsh a writable home dir ([#203](https://github.com/shopware/shopware-operator/issues/203)) ([c80e29d](https://github.com/shopware/shopware-operator/commit/c80e29d85495e30439c9003ef68c4756d212ddde))
* golangci lint ([9d595bf](https://github.com/shopware/shopware-operator/commit/9d595bf6ef3cbc8aa1f4d3cce2d59dc8822d372d))
* goreleaser deprecation ([2755423](https://github.com/shopware/shopware-operator/commit/2755423d7af6820234545bd12f9896465d83ebbe))
* hard coded helm generator ([4edb916](https://github.com/shopware/shopware-operator/commit/4edb916af98cd89884c7c74bb0605d4b87cfd042))
* hooks for setup and migration command ([a7c0e61](https://github.com/shopware/shopware-operator/commit/a7c0e618703d1800e37c26627275c61ddd1a305d))
* hooks for setup and migration command ([904e2e1](https://github.com/shopware/shopware-operator/commit/904e2e1e13ad97d803118871558393fc93bbfb43))
* issue with empty PHP_SESSION_SAVE_PATH for deployment-helper ([6dcb1e3](https://github.com/shopware/shopware-operator/commit/6dcb1e37dc3705e03580fb1e69c2858317dcf04a))
* issue with empty PHP_SESSION_SAVE_PATH for deployment-helper ([48eb23e](https://github.com/shopware/shopware-operator/commit/48eb23eba797c26708d84a71057fc6ccfd9f306e))
* issue with error handling on deploymentCondition ([63e7397](https://github.com/shopware/shopware-operator/commit/63e7397eaa88df8a548b6efb5a91a38aec573337))
* issue with setting annotations and labels ([8a49fe2](https://github.com/shopware/shopware-operator/commit/8a49fe279ec6766e9527f0aa2c357af33064ce96))
* issue with store state when on setup or other states ([fc6d240](https://github.com/shopware/shopware-operator/commit/fc6d2408e2a38c587c71358ec27be0a37ae3161d))
* issue with store state when on setup or other states ([a01ba3b](https://github.com/shopware/shopware-operator/commit/a01ba3b2ec7df3b067dff739f22338d46121d2c3))
* issue with store status ([a0e6aa7](https://github.com/shopware/shopware-operator/commit/a0e6aa75028a21898900e562622a31635f5fe7bf))
* job deletion moved to ready state ([7714515](https://github.com/shopware/shopware-operator/commit/7714515b7c74d05de1dad8c01229b14b35501ccf))
* job deletion moved to ready state ([e690ab6](https://github.com/shopware/shopware-operator/commit/e690ab6df57ebc52a2f7c2faab5b5ed5f06980d9))
* job fallback for checking ([eea9125](https://github.com/shopware/shopware-operator/commit/eea9125391cbdde33850df270ad8dcc1f74f66ba))
* label name does not match regex ([f3c05ed](https://github.com/shopware/shopware-operator/commit/f3c05edd1ecf902d45f0fa3028eafc2e0a6d8ffd))
* label of snapshot type ([3bc5f23](https://github.com/shopware/shopware-operator/commit/3bc5f23a81aef6a9d1c6c4ed3329d1597fa899ab))
* lable overwrite ([df78629](https://github.com/shopware/shopware-operator/commit/df7862914c0b1dcbb9782eae3dbf3813ddfb11b4))
* lint pipeline ([a19809f](https://github.com/shopware/shopware-operator/commit/a19809f3ec3147a1c4328ede9c98c6a9f0bfca94))
* linter issues ([7ab8f9d](https://github.com/shopware/shopware-operator/commit/7ab8f9de2ddbdc35573cd45db403c1d808c3fbcb))
* logger wrong function usage ([b79f8a5](https://github.com/shopware/shopware-operator/commit/b79f8a535e085ec99ef3760408f75a729e918999))
* make hook after and before optional ([31e8361](https://github.com/shopware/shopware-operator/commit/31e83611023a749ea689ffccd3062e8b3bd3e869))
* make hook after and before optional ([56761c6](https://github.com/shopware/shopware-operator/commit/56761c66624a8d655b79bcdf6382fc07867ef1df))
* make terminationGracePeriod optional ([ef83c12](https://github.com/shopware/shopware-operator/commit/ef83c12f2ff4cebc0db9c2695fadef8a5390a159))
* Makefile using nats in develop mode ([c00b08e](https://github.com/shopware/shopware-operator/commit/c00b08ef92774a5ca38f4f0d043626f611a55da8))
* merge issues ([1804f0d](https://github.com/shopware/shopware-operator/commit/1804f0df86789c41f9f20a4c27b9672e852ee52d))
* migration name ([5da0da8](https://github.com/shopware/shopware-operator/commit/5da0da802ae03d2a0f21d9f3e9fda4a69a5c8eff))
* migration was checking for wrong container ([e6dda55](https://github.com/shopware/shopware-operator/commit/e6dda556e3ae3bb5d68fe77a7c1d2650bef38886))
* migration was checking for wrong container ([d2d1703](https://github.com/shopware/shopware-operator/commit/d2d1703701917719997a183c7cef55aa387f3504))
* missing annotation fields ([0754021](https://github.com/shopware/shopware-operator/commit/075402165950674a538cb4720c5765b0dac566cc))
* missing deepcopy function ([2520d49](https://github.com/shopware/shopware-operator/commit/2520d495bf2d1d7112d2bce4924f5d48900fc47a))
* missing ingress check ([5299229](https://github.com/shopware/shopware-operator/commit/5299229b6295c3392b2ad080e782c665e30fa1c4))
* missing license files ([39a5cb4](https://github.com/shopware/shopware-operator/commit/39a5cb436fa83310b18210119f7bb81e463adf37))
* missing license files ([d17dbf2](https://github.com/shopware/shopware-operator/commit/d17dbf234107c4fd1a840ffc46a8942c8965c466))
* missing patch rights for cronjobs ([a36af6d](https://github.com/shopware/shopware-operator/commit/a36af6d7307f2a042f0d27f1f3c5a9cb8c6e6804))
* missing policies ([2a36105](https://github.com/shopware/shopware-operator/commit/2a36105c5609ad987801bb0435beadc3ddb4da8b))
* missing release please config ([ce5ebac](https://github.com/shopware/shopware-operator/commit/ce5ebacabade2a8d05769444c2093384ec912e55))
* missing release please config ([3e829f1](https://github.com/shopware/shopware-operator/commit/3e829f16502dd9c47cd5559238506dd810a690a4))
* missing resources for migration job ([59afbc0](https://github.com/shopware/shopware-operator/commit/59afbc060c59fbb78099340bb6a2d4896a178ab5))
* missing vm for jobs ([ec2c855](https://github.com/shopware/shopware-operator/commit/ec2c855446d729556a2018583b56f8c88c22a396))
* missing vm for jobs ([3584996](https://github.com/shopware/shopware-operator/commit/3584996eed8c93d33ed3f7199dfd9315fed5007f))
* multiple container job check ([d885fa1](https://github.com/shopware/shopware-operator/commit/d885fa10cc31422ab898c5d4ecda33a1093237b0))
* mysql ops and pipe stderr ([#154](https://github.com/shopware/shopware-operator/issues/154)) ([ec865e9](https://github.com/shopware/shopware-operator/commit/ec865e93deb427e7070b175bf72cf4ae5f3a3275))
* naming and create proper helm chart with namespace ([913277a](https://github.com/shopware/shopware-operator/commit/913277af27015693d3caa36df24caac265ca0a1d))
* operator-sdk rename manager to main ([51190dc](https://github.com/shopware/shopware-operator/commit/51190dcdcce90fb995992d8c58c5124115b5ced1))
* owner reference in k8s util ([6e86309](https://github.com/shopware/shopware-operator/commit/6e863099dc9305d6467119057516fd865c74b483))
* panic when logger is nil ([#147](https://github.com/shopware/shopware-operator/issues/147)) ([e3ad4ac](https://github.com/shopware/shopware-operator/commit/e3ad4aca54e6a89762ee0618f119c354b4f2657c))
* pin SHA for Github actions ([#201](https://github.com/shopware/shopware-operator/issues/201)) ([96697bd](https://github.com/shopware/shopware-operator/commit/96697bdd5114056bc0f4c9674d1f5dcf27c749cd))
* pipeline push snapshot ([e8c129b](https://github.com/shopware/shopware-operator/commit/e8c129ba5cd8f749f8fc3fd6b941ea018e0ebe9b))
* rbac generation ([468a856](https://github.com/shopware/shopware-operator/commit/468a856900ec9df234ee1a02e27c9c541a03613b))
* rbac kustomization ([a2c8c6d](https://github.com/shopware/shopware-operator/commit/a2c8c6dd177904b0dc8b959c88443b33e7afc843))
* reconcile every time cronJob ([495a8f2](https://github.com/shopware/shopware-operator/commit/495a8f2bd5e15129808122efaa3a81cf8e80a9df))
* reconcile on issue is now waiting 2 seconds ([7a3d221](https://github.com/shopware/shopware-operator/commit/7a3d221095eee644ada1620f0396d984d0d19415))
* redis sentinel support ([51c7c40](https://github.com/shopware/shopware-operator/commit/51c7c40e0b6ec90ea4417d86fa872c411e6cb983))
* redis sentinel support ([49afa06](https://github.com/shopware/shopware-operator/commit/49afa06a15f084f1f55533bcb31046fc845b6c84))
* release pipeline ([e9aec49](https://github.com/shopware/shopware-operator/commit/e9aec49ff5c5f4d3b3ebf33bc9de40c4260b5378))
* release pipeline ([663b316](https://github.com/shopware/shopware-operator/commit/663b3161a2a26c33f9cb654682399f3226ba2c83))
* release please ([3ce2318](https://github.com/shopware/shopware-operator/commit/3ce2318f011f082d49e21930242f96d3bc711721))
* release please ([07d56cb](https://github.com/shopware/shopware-operator/commit/07d56cb5eb7ee8c6bf8a8280ae40bdf80d3b22aa))
* remove build makefile dublicated entry ([afa4388](https://github.com/shopware/shopware-operator/commit/afa4388a65028ed9a5063fc23a2eb28b94e4308f))
* remove composer plugin loader as it makes problems ([93b9cc2](https://github.com/shopware/shopware-operator/commit/93b9cc2a72697ec2390b0d2edbb6065d26ca6493))
* remove composer plugin loader as it makes problems ([e981388](https://github.com/shopware/shopware-operator/commit/e9813889e916d260730f7199198b2def1b03a9d6))
* remove consumer name form MESSENGER_TRANSPORT_DSN ([6c6812a](https://github.com/shopware/shopware-operator/commit/6c6812a1e9c44da8f23582aa39c067c432b8129a))
* remove deletions of containers after job finishes ([b368cba](https://github.com/shopware/shopware-operator/commit/b368cbad349afbaf075d3f46dcff7975b6b5e19c))
* remove deletions of containers after job finishes ([55434e1](https://github.com/shopware/shopware-operator/commit/55434e15059836748ab69fb1354ef4becc51fe40))
* remove v3 for amd images ([fab6f72](https://github.com/shopware/shopware-operator/commit/fab6f728ac6e373c7b7849656ff945acf6b7b0cb))
* remove v3 for amd images ([343d09c](https://github.com/shopware/shopware-operator/commit/343d09c97993be1ea0856e45f0c2b824a646dc12))
* removed pdb label ([b3482a5](https://github.com/shopware/shopware-operator/commit/b3482a548ee1677bc9ac5447920b0c0af9dda331))
* rename default labels ([222b925](https://github.com/shopware/shopware-operator/commit/222b9253154190d622eac7d64aaf0489d4f407a6))
* rename labels to domain labels ([5055568](https://github.com/shopware/shopware-operator/commit/50555682789dce76c9bcfd7d9fa1f95b3578de29))
* respond to copilot review ([b46b0c3](https://github.com/shopware/shopware-operator/commit/b46b0c33d78ed7a1b974b2908e306714209834e0))
* run setup job with correct command ([64bcab6](https://github.com/shopware/shopware-operator/commit/64bcab6dc02965df08c8c863c117b03a7ff33d1a))
* run setup job with correct command ([c727587](https://github.com/shopware/shopware-operator/commit/c727587771911a12bcbbe0761ffff9fa793f40fc))
* set default image version for snapshot in crd ([43d3a05](https://github.com/shopware/shopware-operator/commit/43d3a057f350c360d4ed0a3d5aaaed8b65580021))
* skip check if irsa is used ([c0abf26](https://github.com/shopware/shopware-operator/commit/c0abf265a51a21228965e6c11ec2e79d28ff3446))
* snapshot backup: handle root folder ([#174](https://github.com/shopware/shopware-operator/issues/174)) ([4ddc2b6](https://github.com/shopware/shopware-operator/commit/4ddc2b6c2c6541e77613411be3b226211e7a4dab))
* snapshot cli: reduce memory footprint ([#179](https://github.com/shopware/shopware-operator/issues/179)) ([a513ca4](https://github.com/shopware/shopware-operator/commit/a513ca4258aad51a52ef4acab653c8cc4a122965))
* snapshot job name to avoid 63 char limit ([130ba7a](https://github.com/shopware/shopware-operator/commit/130ba7a6d457b513988d9f1be57e7b7c3e0fe901))
* snapshot resource limits and tweaks ([#181](https://github.com/shopware/shopware-operator/issues/181)) ([6bbdf14](https://github.com/shopware/shopware-operator/commit/6bbdf14840f7935cdbf78bbbea89672096a4ac92))
* stacktrace on ok error ([f6cd83f](https://github.com/shopware/shopware-operator/commit/f6cd83f25b36b4c4fb118d145180216506f2568f))
* third party license generation ([1d742b4](https://github.com/shopware/shopware-operator/commit/1d742b40ee5931bdf5aba9e35176bd9514420965))
* Timing checks on job completed ([eabbef4](https://github.com/shopware/shopware-operator/commit/eabbef45f397d24992982d615559c483289eec6b))
* Timing checks on job completed ([94ced95](https://github.com/shopware/shopware-operator/commit/94ced95b51d352b2f73fea14969539bd2cba10a2))
* type Component ([52cb202](https://github.com/shopware/shopware-operator/commit/52cb2022cada872c070c17013e83a2c7a0ae0620))
* type in rbac for snapshot resources ([905c933](https://github.com/shopware/shopware-operator/commit/905c9332fc4546b407f910b0d0adfc7519554a8c))
* typo ([294a881](https://github.com/shopware/shopware-operator/commit/294a8814320751be7985e853f4cd7fa651cc9f32))
* typo ([923fe41](https://github.com/shopware/shopware-operator/commit/923fe4158472c08d44055be955762709ce63fe03))
* typo ([b009819](https://github.com/shopware/shopware-operator/commit/b009819e949a8bbf7a0ae275c27d5f0973e2533a))
* typo ([6e6d7b7](https://github.com/shopware/shopware-operator/commit/6e6d7b7426aa8bea19cd295e342933af80ee3212))
* typo ([80f9d25](https://github.com/shopware/shopware-operator/commit/80f9d259c1b3a57ae78caca97fc033043ea621a0))
* typo redis issue ([1ac770e](https://github.com/shopware/shopware-operator/commit/1ac770e33712f61ac1a589d689ab6822fb7db8ba))
* typo redis issue ([f05ebaf](https://github.com/shopware/shopware-operator/commit/f05ebaf851a8d41dd69e91f7dd8fb6a3872ab465))
* unknown database error ([83a5f58](https://github.com/shopware/shopware-operator/commit/83a5f58ac8a54ee4228b2098a8f90073cad746a6))
* unknown database error ([a8b8c8a](https://github.com/shopware/shopware-operator/commit/a8b8c8afea4b1aab0032d3dfe5257d1f0e817ffb))
* uppercase json tag for scheduledTask ([6f804d9](https://github.com/shopware/shopware-operator/commit/6f804d98b26bd1dc632fb06be615099fe68f4d21))
* use correct annotations and labels ([28c3642](https://github.com/shopware/shopware-operator/commit/28c36422cbf4aededf89cad1073c7007c3d096f4))
* Use correct type on condition when error is returned ([7706877](https://github.com/shopware/shopware-operator/commit/770687747d1d6b1db6157d91b106f436e08f5552))
* use new service account in container spec ([189301c](https://github.com/shopware/shopware-operator/commit/189301c99c962403d1aa26440870c9acaa86c98d))
* use ready for status condition ([d559a0e](https://github.com/shopware/shopware-operator/commit/d559a0e429428def65efe091f103e1914d23fc36))
* use replace and create for crd ([9db6602](https://github.com/shopware/shopware-operator/commit/9db6602265ab4a3c7bf806a764acdbaadd431675))
* use util function in service selector ([8293733](https://github.com/shopware/shopware-operator/commit/8293733936321b75dbe90fd35245363a663087c5))
* use util function in service selector ([2301b2a](https://github.com/shopware/shopware-operator/commit/2301b2a16c312a697d4afc9b99eb4d4d529e5fc6))
* Use worker deployment when checking store state ([17ad73d](https://github.com/shopware/shopware-operator/commit/17ad73d7f483489e4c6a2030981b91477d724e65))
* Use worker deployment when checking store state ([ab23a2a](https://github.com/shopware/shopware-operator/commit/ab23a2a963226509b66b0c4a136ad87c95470c7a))
* using v1 for pdb and not v1beta ([a60f77f](https://github.com/shopware/shopware-operator/commit/a60f77fb9243092d01a6b0ae91d2a7acd8508be4))
* using wrong job struct on job recreate ([6e86e9a](https://github.com/shopware/shopware-operator/commit/6e86e9abc0beec2a5b0945fbe5d0ae3fe170fe7d))
* using wrong job struct on job recreate ([12056f7](https://github.com/shopware/shopware-operator/commit/12056f7a9532cbd56f26a62c7c2fca48e60353a5))
* Wrong check for unavailableReplicas ([4b31ec5](https://github.com/shopware/shopware-operator/commit/4b31ec5bd970b3bbf58a3fd717fa9af8df833d9c))
* wrong logger call ([b05d43d](https://github.com/shopware/shopware-operator/commit/b05d43dd2069b1e04270ba847ef7786d3d8dcd14))
* wrong redis host for worker ([3d36867](https://github.com/shopware/shopware-operator/commit/3d368674a9388916d51c8b1200aaa0e227b6b14c))
* wrong return code ([a52aeff](https://github.com/shopware/shopware-operator/commit/a52aeff96c53587f45fe37bcbceca13548ae1257))
* wrong usage of default ([16fee41](https://github.com/shopware/shopware-operator/commit/16fee416aa3be636f0bcc3d3df82d367412135ec))
