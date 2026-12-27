# 1. Service Account khusus GitHub Actions
resource "google_service_account" "github_actions" {
  account_id   = "github-actions-deployer"
  display_name = "GitHub Actions Deployer"
  project      = google_project.main.project_id
  depends_on   = [google_project_service.apis]
}

# 2. Berikan 3 Role Minimal ke Service Account
resource "google_project_iam_member" "github_roles" {
  for_each = toset([
    "roles/artifactregistry.writer", # Push Docker image
    "roles/run.admin",               # Deploy ke Cloud Run
    "roles/iam.serviceAccountUser",  # Menjalankan service atas nama runtime SA
  ])

  project = google_project.main.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.github_actions.email}"
}

# 3. Workload Identity Pool
resource "google_iam_workload_identity_pool" "github_pool" {
  workload_identity_pool_id = "github-pool"
  display_name              = "GitHub Actions Pool"
  project                   = google_project.main.project_id
  depends_on                = [google_project_service.apis]
}

# 4. Workload Identity Provider (Dikunci khusus ke repo fn121/temanbelajar)
resource "google_iam_workload_identity_pool_provider" "github_provider" {
  workload_identity_pool_id          = google_iam_workload_identity_pool.github_pool.workload_identity_pool_id
  workload_identity_pool_provider_id = "github-provider"
  display_name                       = "GitHub Provider"
  project                            = google_project.main.project_id

   attribute_mapping = {
    "google.subject"       = "assertion.sub"
    "attribute.actor"      = "assertion.actor"
    "attribute.aud"        = "assertion.aud"
    "attribute.repository" = "assertion.repository"
  }

  attribute_condition = <<EOT
    attribute.repository == "fn121/temanbelajar" &&
    assertion.ref == "refs/heads/main" &&
    assertion.ref_type == "branch"
EOT

  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }

  depends_on = [
    google_project_service.apis
  ]
}

# 5. Hubungkan Repo GitHub dengan Service Account
resource "google_service_account_iam_member" "wif_bind" {
  service_account_id = google_service_account.github_actions.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github_pool.name}/attribute.repository/fn121/temanbelajar"
}

output "wif_provider" {
  description = "Copy nilai ini ke GitHub Secret: WIF_PROVIDER"
  value       = google_iam_workload_identity_pool_provider.github_provider.name
}

output "gcp_sa_email" {
  description = "Copy nilai ini ke GitHub Secret: GCP_SA_EMAIL"
  value       = google_service_account.github_actions.email
}