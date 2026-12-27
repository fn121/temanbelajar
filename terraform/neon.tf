
provider "neon" {}

resource "neon_project" "main" {
  name      = var.neon_project_name
  region_id = var.neon_region
  pg_version = 17
  history_retention_seconds = 21600
}

variable "neon_project_name" {
  description = "Neon project name"
  type        = string
}

variable "neon_region" {
  description = "Neon deployment region"
  type        = string
}