output "gateway_url" {
  description = "MCP endpoint URL for the gateway"
  value       = aws_bedrockagentcore_gateway.this.gateway_url
}

output "gateway_id" {
  description = "Gateway identifier"
  value       = aws_bedrockagentcore_gateway.this.gateway_id
}

output "token_url" {
  description = "Cognito OAuth2 token endpoint (client_credentials)"
  value       = local.token_url
}

output "scope" {
  description = "OAuth2 scope to request"
  value       = local.scope
}

output "client_id" {
  description = "Cognito M2M app client id"
  value       = aws_cognito_user_pool_client.m2m.id
}

output "client_secret" {
  description = "Cognito M2M app client secret"
  value       = aws_cognito_user_pool_client.m2m.client_secret
  sensitive   = true
}
