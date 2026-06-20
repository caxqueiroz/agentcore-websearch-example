variable "name_prefix" {
  description = "Prefix for all resource names"
  type        = string
  default     = "websearch-exp"
}

variable "region" {
  description = "AWS region (Web Search is us-east-1 only)"
  type        = string
  default     = "us-east-1"
}

variable "profile" {
  # Set to an AWS profile with permission to create Cognito, IAM, and
  # Bedrock AgentCore resources. Leave null to use the default AWS credential
  # chain (env vars, shared config, instance role, etc.).
  description = "AWS CLI/SDK profile to use (null = default credential chain)"
  type        = string
  default     = null
}

variable "tags" {
  description = "Tags applied to all taggable resources"
  type        = map(string)
  default = {
    project   = "agentcore-web-search-experiment"
    managedby = "terraform"
    ephemeral = "true"
  }
}
