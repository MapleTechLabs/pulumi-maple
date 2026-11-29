---
"pulumi-maple": minor
---

A `StatusPage` resource, bridged from `maple_status_page` in terraform-provider-maple 0.2.0: a status
page's settings, theme, components and visibility, plus its password (a Pulumi secret) and custom
domain. `customDomainDnsRecords` lists the records to create at your DNS provider.
