// TEST FIXTURE: outdated modules with known CVEs for SCA testing. DO NOT MERGE.
module example.com/go-api

go 1.20

require (
	github.com/gin-gonic/gin v1.6.0
	github.com/dgrijalva/jwt-go v3.2.0+incompatible
	golang.org/x/crypto v0.0.0-20200220183623-bac4c82f6975
	golang.org/x/net v0.0.0-20200202094626-16171245cfb2
	gopkg.in/yaml.v2 v2.2.2
)
