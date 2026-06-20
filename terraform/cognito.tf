locals {
  resource_server_id = "websearch"
  scope_name         = "invoke"
  scope              = "${local.resource_server_id}/${local.scope_name}"
  # Domain prefix must be globally unique and lowercase.
  domain_prefix = "${var.name_prefix}-${data.aws_caller_identity.current.account_id}"
  token_url     = "https://${aws_cognito_user_pool_domain.this.domain}.auth.${data.aws_region.current.region}.amazoncognito.com/oauth2/token"
  issuer        = "https://cognito-idp.${data.aws_region.current.region}.amazonaws.com/${aws_cognito_user_pool.this.id}"
}

resource "aws_cognito_user_pool" "this" {
  name = "${var.name_prefix}-pool"
}

resource "aws_cognito_user_pool_domain" "this" {
  domain       = local.domain_prefix
  user_pool_id = aws_cognito_user_pool.this.id
}

resource "aws_cognito_resource_server" "this" {
  identifier   = local.resource_server_id
  name         = "${var.name_prefix}-rs"
  user_pool_id = aws_cognito_user_pool.this.id

  scope {
    scope_name        = local.scope_name
    scope_description = "Invoke the AgentCore web search gateway"
  }
}

resource "aws_cognito_user_pool_client" "m2m" {
  name                                 = "${var.name_prefix}-m2m"
  user_pool_id                         = aws_cognito_user_pool.this.id
  generate_secret                      = true
  allowed_oauth_flows_user_pool_client = true
  allowed_oauth_flows                  = ["client_credentials"]
  allowed_oauth_scopes                 = [local.scope]
  supported_identity_providers         = ["COGNITO"]

  depends_on = [aws_cognito_resource_server.this]
}
