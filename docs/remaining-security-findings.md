# Remaining security findings

Scope: security issues reachable through HTTP(S) traffic. Exposure depends on the deployment conditions listed below.

## 1. Shared proxy cache can disclose personalized responses

**Priority: High.** When reverse-proxy `caching` is enabled, Edgerouter uses a private-cache library as a shared cache. The library can reuse responses across callers despite `Vary` or `Cache-Control: private`. This is unsafe for responses that vary by user credentials or forwarded hostname. [Proxy cache setup](../pkg/erbackend/reverseproxybackend/reverseproxy.go#L118-L143)

**Next step:** Disable caching for personalized routes and purge their old proxy cache entries. Remove the built-in proxy cache; use a maintained shared cache for explicitly public content if needed.

## 2. SSO bearer tokens appear in access logs

**Priority: High.** The SSO callback accepts a bearer JWT in the query string, and the access logger records the full request URI and referrer. Log readers may obtain a reusable token, subject to its expiry and access policy. [Access logger](../pkg/erserver/accesslog.go#L17-L33) | [SSO callback](https://github.com/function61/id/blob/b9d5a88d2b97/pkg/idclient/authgateway.go#L127-L163)

**Next step:** Log escaped paths without query strings and omit referrers or log only their origin. Review access to retained logs and other log sinks. Longer term, replace URL-carried bearer tokens with single-use authorization codes exchanged server-to-server.

## 3. IP filtering can grant unintended access

The router reads rules from a hard-coded path; if the file is missing, filtering is disabled. When rules are present, a matching `allow_all` takes precedence over an overlapping `allow_specified` rule. Other authentication still applies. [Rules path](../pkg/erserver/serve.go#L111-L118) | [Rule loading and ordering](../pkg/erserver/ipfilter.go#L92-L124)

**Next step:** Require a valid rules file when filtering is enabled, make disabling it explicit, and reject overlapping rules or define their precedence.

## 4. Reverse-proxy header policy is not reliably enforced

The proxy sets configured upstream headers before Go removes hop-by-hop headers. It also does not consistently replace client-supplied forwarding metadata with trusted values. Impact depends on how the origin treats missing headers and which forwarding values it trusts. [Proxy header handling](../pkg/erbackend/reverseproxybackend/reverseproxy.go#L70-L114)

**Next step:** Use `ReverseProxy.Rewrite` to set authoritative headers after sanitization and rebuild forwarding metadata from trusted inputs.

## 5. Turbocharger bypasses origin access checks by design

Turbocharger serves matching paths from the manifest without contacting the origin. Edgerouter's own authentication and IP checks still apply, but origin-side access checks do not. The [public-content-only requirement](../pkg/turbocharger/README.md#access-control) is documented, not enforced by the middleware. No affected deployment was established. The separate malformed-advertisement refresh crash was fixed in `f98a2f3`. [Request dispatch](../pkg/turbocharger/middleware.go#L62-L77)

**Operator action:** Keep protected content on a separate, non-accelerated prefix.

## 6. A bare admin mount exposes infrastructure details

The read-only admin backend is not enabled by default. If mounted without an authentication wrapper, it exposes route definitions, origin addresses, Lambda identifiers, and the router version to callers who pass IP filtering. [Backend factory](../pkg/erserver/backendfactory.go#L75-L77) | [Admin output](../pkg/erbackend/edgerouteradminbackend/adminui.go#L51-L69)

**Next step:** Require authentication for admin mounts during configuration loading.
