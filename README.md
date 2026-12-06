# DreamhostApi

v1 documentation: [![Go Reference](https://pkg.go.dev/badge/github.com/djotaku/dreamhostapi.svg)](https://pkg.go.dev/github.com/djotaku/dreamhostapi) 
v2 documentation: [![Go Reference](https://pkg.go.dev/badge/github.com/djotaku/dreamhostapi.svg)](https://pkg.go.dev/github.com/djotaku/dreamhostapi/v2) 


This package was spun out of my [DreamHost_DNS_Go](https://github.com/djotaku/dreamhost_dns_go) program so that it can be the basis of other small DreamHost utility programs. It provides a Go library to access the Dreamhost API, naturally.

## Dreamhost API Versions

v1 and v2 of this codebase support a deprecated Dreamhost API. It was focused on the DNS endpoints.

v3 (currently being created) will initially support the new DNS API. I might add in support for the other endpoints, but since I'm currently not using them, I wouldn't be able to properly test the endpoints. 

### Official Dreamhost API (2026) v1

*note: even though this is a new API, Dreamhost has versioned it as version 1*

The dreamhost API documentation can be found at https://developers.dreamhost.com/#description/introduction

You will generally need to create an API key to use with most (all?) endpoints. When you create your API key(s) you can set permissions (think of the Github tokens). You can set read and write permissions. Different endpoints will require API keys that adhere to thoes permissions.

- Account 
    - Account Overview (auth required) - not implemented
- Websites
    - Websites Overview (auth required) - not implemented
    - Website Logs (auth required) - not implemented
    - Website Traffic (auth required) - not implemented
    - Website Performance (auth required) - not implemented
- DNS
    - DNS Overview (auth required)
        - List DNS Records (auth required) (dns:read permissions) - implemented, but do not use the API just yet. Return types/values may change
    - DNS Management (auth required) - Add, Update, and Delete - implemented, but do not use the API just yet. Return types/values may change
- Servers
    - Servers Overview (auth required) - not implemented
    - Server Operations (auth required) - not implemented
    - Server Users (auth required) - not implemented
- Email
    - Announcement Lists (auth required) - not implemented
- Tasks
    - Tasks Overview (auth required) - not implemented

## Repo notes

Forge note: I am currently evaluating moving to Tangled to host this code. For now I will push updates to both Github and Tangled (since Tangled is just in alpha at the moment).

Migrated this repo to being managed by JJ
