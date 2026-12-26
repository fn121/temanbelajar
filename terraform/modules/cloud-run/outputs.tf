output "uri" {
  value = google_cloud_run_v2_service.this.uri
}

output "service_name" {
  value = google_cloud_run_v2_service.this.name
}

output "wif_provider" {
  description = "Copy nilai ini ke GitHub Secret: WIF_PROVIDER"
  value       = google_iam_workload_identity_pool_provider.github_provider.name
}

output "gcp_sa_email" {
  description = "Copy nilai ini ke GitHub Secret: GCP_SA_EMAIL"
  value       = google_service_account.github_actions.email
}
