# Changelog

## 1.0.0 (2026-12-26)


### Features

* add 4-step Inertia setup wizard UI for fresh and migration installs ([a7d2957](https://github.com/bphndigitalservice/ildis-go/commit/a7d2957064dc54407eaceb2407553ce01da83d7a))
* add advanced document filtering, pagination, and enhanced detail views ([bb74734](https://github.com/bphndigitalservice/ildis-go/commit/bb747347798db326bca21d80e4aa71b159ac8051))
* add COPY-staged idempotent ildis:migrate-db command ([abd22fa](https://github.com/bphndigitalservice/ildis-go/commit/abd22fa0c1a939910b0cddf834d169c867721298))
* add core documents schema, slug service, and search vector ([0363bd8](https://github.com/bphndigitalservice/ildis-go/commit/0363bd834aaf409d4cedb0df07b51dead38656e9))
* add Docker configuration, CI release workflows, and commitlint setup ([85531da](https://github.com/bphndigitalservice/ildis-go/commit/85531dab0e3e51c476d6a306b767225a09732bcd))
* add dual storage helper and protected document file routes ([c212db1](https://github.com/bphndigitalservice/ildis-go/commit/c212db196b6d354b148d4c2d53b356343cc726bd))
* add English reference and taxonomy tables ([610aca7](https://github.com/bphndigitalservice/ildis-go/commit/610aca74e1df0f4ccd58b1dedba6786289fa9367))
* add ildis:migrate-files and ildis:migrate commands ([e8251d1](https://github.com/bphndigitalservice/ildis-go/commit/e8251d1baadfb83cfd7396daba015c9723bd4597))
* add JDIHN feed, visitor stats, slug, and user commands ([9240e4e](https://github.com/bphndigitalservice/ildis-go/commit/9240e4eb64b272d4b50e106f829f290dfd5b43e7))
* add JDIHN institution member type catalog and regulation naming service ([717cba0](https://github.com/bphndigitalservice/ildis-go/commit/717cba0d7a367caed08b0f7aae5bb506298da4b3))
* add legislation, CMS, and analytics tables ([8dbbd43](https://github.com/bphndigitalservice/ildis-go/commit/8dbbd430ecee3dda983945e450040803ed93bbef))
* add member_type and website fields to admin site settings ([0d38810](https://github.com/bphndigitalservice/ildis-go/commit/0d388109f82fcc6b6dc0ce59b2db507aea1dd9ee))
* add news cover image upload, enhanced public news/profile views, and theme support for beams ([a223045](https://github.com/bphndigitalservice/ildis-go/commit/a223045ee263a8eff2519499cc2bf03a7e3a89ea))
* add public legal catalog, PUU, news, and community pages ([aa0ef4b](https://github.com/bphndigitalservice/ildis-go/commit/aa0ef4b5bae57dc3f6339191d4b39bee4abea733))
* add RBAC-protected admin CMS and workflows ([d8e38b0](https://github.com/bphndigitalservice/ildis-go/commit/d8e38b0c66bc03ea45869e9d58d953792dc754aa))
* add rich text editor, site settings management, and enhanced document filters ([9fd8e71](https://github.com/bphndigitalservice/ildis-go/commit/9fd8e71bae694daf662623ba3ca6fc8f80c78cf4))
* add setup bootstrap service for fresh and migration installations ([a2da847](https://github.com/bphndigitalservice/ildis-go/commit/a2da8478853ef30678ec4fd12ce6ef2083860503))
* add setup wizard middleware, routes, and fresh/migration handlers ([2f49518](https://github.com/bphndigitalservice/ildis-go/commit/2f49518448eb50bcf530441b2cd724dbd66912df))
* add users username auth and RBAC schema ([cd8d040](https://github.com/bphndigitalservice/ildis-go/commit/cd8d0400f2f92e81f7622c7b58d5d70bb2003210))
* initialize new Laravel for Go project structure and core application files ([683179f](https://github.com/bphndigitalservice/ildis-go/commit/683179fee2a34ace5476565db806a00c0bf325cc))
* integrate ReUI design system and MCP configuration ([a0042ff](https://github.com/bphndigitalservice/ildis-go/commit/a0042ffbf185782b94a6bc70f6d2a7a173f13b6e))
* pin institution regulation types and auto-compose non-national document titles ([5bc0ccf](https://github.com/bphndigitalservice/ildis-go/commit/5bc0ccf065e7e70d846b9575f432f1cabc95473d))
* redesign login page with split-screen layout and password visibility toggle ([7c30a42](https://github.com/bphndigitalservice/ildis-go/commit/7c30a42598474b6b7ee996c313db19f0dc89ec28))
* restyle public and admin screens with shadcn ([94f80b2](https://github.com/bphndigitalservice/ildis-go/commit/94f80b2dd7266fb9e76433a26bee2af3aa252488))


### Bug Fixes

* keep migration setup recoverable and map failures to the right fields ([5d8a2a7](https://github.com/bphndigitalservice/ildis-go/commit/5d8a2a7d373900905a0c539ab569f1d54b376b8d))
* **setup:** add advisory lock, admin validation, mysql error checks, and tests ([546cf99](https://github.com/bphndigitalservice/ildis-go/commit/546cf99f7f453caf45a11d1a95de837339fd61d9))
