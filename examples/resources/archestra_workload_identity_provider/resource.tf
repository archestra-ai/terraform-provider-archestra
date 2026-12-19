# An issuer whose signing keys are read from its OIDC discovery document.
resource "archestra_workload_identity_provider" "github_actions" {
  name       = "GitHub Actions"
  issuer     = "https://token.actions.githubusercontent.com"
  key_source = "issuer_metadata"
}

# An issuer the server cannot reach, such as a cluster's service account
# issuer on a private network: paste its public keys. Rotating them means
# updating `jwks`.
resource "archestra_workload_identity_provider" "cluster" {
  name       = "Production cluster"
  issuer     = "https://kubernetes.default.svc.cluster.local"
  key_source = "inline_jwks"
  jwks = jsonencode({
    keys = [{
      kty = "RSA"
      use = "sig"
      alg = "RS256"
      kid = "cluster-2026"
      e   = "AQAB"
      n   = "sl3hCdxyc_2jGjEmXAsvwpZI8FgpgaDtujMlUQSee4QiMEx_xSeZ6gXsk3QV1znJUku9IsI93T5JyuRupdGBohpJZ6ufu97rwHeQkbCRn1IcHQuzf-QvbfLeAJmiFUiBJy6orORig9lCtEMJrvgTtAbv5tR1lngKXb3Fyo9jIOCZ_sx9c0aaZdUMay7U0kFRrtPgNxjq2_TNJCWmW8wnHAJ1UIXaYT6HzZ-enMlUSsWS8jo5tC9boIEAnYY_59txmhfNXZzWu0wVRSH-NxGnLH4_d_f39v7DlsN7qJ-QI8ApY2iH6OtbclWyGJNaUKOImf7j-40M1qD3E75weeB-mw"
    }]
  })
}

# Credentials then name a provider instead of an issuer.
resource "archestra_service_account" "deployer" {
  name = "Deployment automation"
  role = "member"
}

resource "archestra_service_account_federated_credential" "cluster" {
  service_account_id = archestra_service_account.deployer.id
  name               = "Deployer workload"
  provider_id        = archestra_workload_identity_provider.cluster.id
  audience           = "https://archestra.example.com"
  subject            = "system:serviceaccount:deploy:deployer"
}
