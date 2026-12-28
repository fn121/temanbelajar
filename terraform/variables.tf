variable "project_id" {
  description = "ID unik project baru (6-30 karakter, huruf kecil, angka, tanda hubung)"
  type        = string
}

variable "billing_account_id" {
  description = "ID Billing Account (format: XXXXXX-XXXXXX-XXXXXX)"
  type        = string
}

variable "region" {
  type    = string
  default = "asia-southeast2" # Jakarta
}

variable "database_url" {
  type = string
  sensitive = true
}