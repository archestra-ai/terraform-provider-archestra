# An S3 bucket the platform reaches with its own AWS credential chain.
resource "archestra_blob_provider" "finops" {
  name = "FinOps exports"

  s3 = {
    bucket      = "acme-finops"
    region      = "us-east-1"
    key_prefix  = "archestra"
    auth_method = "default_chain"
  }
}

# Google Cloud Storage with a service account key. Credentials are write-only:
# the API never returns them, and removing them clears the stored key.
resource "archestra_blob_provider" "gcs" {
  name = "Billing bucket"

  gcs = {
    bucket      = "acme-billing"
    auth_method = "service_account_key"
  }

  credentials = {
    serviceAccountKey = var.gcs_service_account_key
  }
}

# A folder on the volume mounted into the Archestra pods. Each organization
# writes in its own directory there, so only the folder inside it is chosen.
resource "archestra_blob_provider" "files" {
  name = "Uploaded files"

  filesystem = {
    key_prefix = "uploads"
  }
}

variable "gcs_service_account_key" {
  type      = string
  sensitive = true
}

# The same key read from Google Secret Manager at apply and kept out of plan
# and state. Bump credentials_wo_version to send a new key.
ephemeral "google_secret_manager_secret_version" "gcs_key" {
  secret = "archestra-gcs-service-account-key"
}

resource "archestra_blob_provider" "gcs_write_only" {
  name = "Reports bucket"

  gcs = {
    bucket      = "acme-reports"
    auth_method = "service_account_key"
  }

  credentials_wo = {
    serviceAccountKey = ephemeral.google_secret_manager_secret_version.gcs_key.secret_data
  }
  credentials_wo_version = "1"
}
