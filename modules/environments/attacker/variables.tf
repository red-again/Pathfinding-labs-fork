# variable blocks define input parameters that allow module configuration values to be customized.
variable "attacker_account_id" {
  description = "The account ID of the attacker account"
  # type specifies type validation constraints on variables, enforcing checks on initialization values.
  type        = string
}

variable "resource_suffix" {
  description = "Random suffix for globally unique resources"
  type        = string
}
