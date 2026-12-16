# Security

Please report vulnerabilities privately through GitHub's
[security advisory form](https://github.com/SamMorrowDrums/vdjscript-go/security/advisories/new)
rather than in a public issue.

The library sends VirtualDJ scripts to a Network Control endpoint you
configure. Keep that endpoint on loopback: HTTP does not encrypt the bearer
token.
