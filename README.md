# AgentCore Web Search Example

A small, self-contained example: a Go CLI that runs web searches through Amazon
Bedrock AgentCore's built-in **Web Search** tool, with all AWS infrastructure
managed by Terraform so it can be torn down completely after use.

> **Cost:** ~$0.007 per query (Web Search is $7 / 1,000 queries).
> **Region:** `us-east-1` (the only region where the Web Search connector is GA).

## How it works

```
Go CLI ──client_credentials──▶ Cognito (token)
       ──MCP over HTTPS, Bearer JWT──▶ AgentCore Gateway ──▶ Web Search connector
```

Terraform provisions a Cognito machine-to-machine client (for the gateway's
inbound JWT auth), an IAM execution role, the AgentCore Gateway, and the
web-search target. The CLI fetches a token, opens an MCP session to the gateway,
discovers the namespaced `WebSearch` tool via `tools/list`, calls it, and prints
the results.

## Prerequisites

- Terraform >= 1.9 and the AWS provider >= 6.20 (has the `bedrockagentcore_*` resources).
- AWS CLI v2 with `bedrock-agentcore-control` available.
- Go >= 1.26.
- AWS credentials with permission to create Cognito, IAM, and Bedrock AgentCore
  resources in `us-east-1`. Use the default credential chain, or set a profile:
  `export AWS_PROFILE=<your-profile>` (or pass `-var profile=<your-profile>` to Terraform).

## 1. Provision

```bash
terraform -chdir=terraform init
terraform -chdir=terraform apply
```

Wait until the gateway target is `READY`:

```bash
GID=$(terraform -chdir=terraform output -raw gateway_id)
aws bedrock-agentcore-control list-gateway-targets --region us-east-1 \
  --gateway-identifier "$GID" --query 'items[].{name:name,status:status}'
```

## 2. Configure the CLI

```bash
export GATEWAY_URL=$(terraform -chdir=terraform output -raw gateway_url)
export TOKEN_URL=$(terraform -chdir=terraform output -raw token_url)
export CLIENT_ID=$(terraform -chdir=terraform output -raw client_id)
export CLIENT_SECRET=$(terraform -chdir=terraform output -raw client_secret)
export SCOPE=$(terraform -chdir=terraform output -raw scope)
export MAX_RESULTS=5   # optional, 1-25, default 5
```

## 3. Run a search

```bash
go run ./cmd/websearch "what shipped in go 1.26"
```

The query must be 200 characters or fewer.

## 4. Destroy everything

```bash
terraform -chdir=terraform destroy
```

This deletes the gateway target (via the AWS CLI destroy provisioner), the
gateway, the IAM role, and all Cognito resources.

## Acceptable use

Per AWS terms, retain and display the source citations/links from search
results; do not bulk-extract or build a competing index.
