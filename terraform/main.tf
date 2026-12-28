terraform {
  required_version = ">= 1.5.0"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 8.12"
    }

    neon = {
      source  = "kislerdm/neon"
      version = "~> 0.18.0"
    }
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}


resource "google_project" "main" {
  name            = var.project_id
  project_id      = var.project_id
  billing_account = var.billing_account_id
  deletion_policy = "PREVENT"
}

# 1. Aktifkan API GCP yang dibutuhkan
resource "google_project_service" "apis" {
  for_each = toset([
    "serviceusage",
    "cloudresourcemanager",
    "run",
    "artifactregistry",

    # wif
    "iam",           
    "iamcredentials",
    "sts",
  ])

  project            = google_project.main.project_id
  service            = "${each.value}.googleapis.com"
  disable_on_destroy = false
}

# 2. Artifact Registry untuk menyimpan Docker image server & frontend
resource "google_artifact_registry_repository" "docker_repo" {
  location      = var.region
  repository_id = "app-repo"
  description   = "Docker repository untuk server dan frontend"
  format        = "DOCKER"

   # WAJIB false agar GCP benar-benar menghapus image (bukan sekadar simulasi)
  cleanup_policy_dry_run = false

  # 1. Policy Hapus: Sapu bersih semua image (baik yang ada tag maupun untagged)
  cleanup_policies {
    id     = "delete-all-images"
    action = "DELETE"
    condition {
      tag_state = "ANY"
    }
  }

  # 2. Policy Simpan: Kecualikan N versi terbaru per package/service agar tidak ikut terhapus
  cleanup_policies {
    id     = "keep-latest-versions"
    action = "KEEP"
    most_recent_versions {
      keep_count = 2 # Cukup simpan 2 versi terbaru (aktif + 1 cadangan rollback)
    }
  }

  depends_on = [google_project_service.apis]
}

# 3. Deploy Server (Backend)
module "server" {
  source       = "./modules/cloud-run"
  service_name = "server"
  region       = var.region
  port         = 8080

  env_vars = {
    NODE_ENV = "production"
    DATABASE_URL = var.database_url

  }

  # Buka komentar di bawah jika sudah membuat secret di Secret Manager
  # secret_env_vars = {
  #   DATABASE_URL = "nama-secret-db-kamu"
  # }

  depends_on = [google_project_service.apis]
}

# 4. Deploy Frontend
module "frontend" {
  source       = "./modules/cloud-run"
  service_name = "frontend"
  region       = var.region
  port         = 3000 # Umumnya 3000 (Next.js/Node) atau 80 (Nginx/Vite)

  env_vars = {
    API_URL = module.server.uri
  }

  depends_on = [google_project_service.apis]
}

# 5. Outputs
output "artifact_registry_url" {
  value = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.docker_repo.repository_id}"
}

output "server_url" {
  value = module.server.uri
}

output "frontend_url" {
  value = module.frontend.uri
}
