package awsdevopsagent

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnServicePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var exchangeParameters interface{}
//
//   cfnServiceMixinProps := &CfnServiceMixinProps{
//   	ExchangeUrlPrivateConnectionName: jsii.String("exchangeUrlPrivateConnectionName"),
//   	KmsKeyArn: jsii.String("kmsKeyArn"),
//   	Name: jsii.String("name"),
//   	PrivateConnectionName: jsii.String("privateConnectionName"),
//   	ServiceDetails: &ServiceDetailsProperty{
//   		AzureIdentity: &AzureIdentityServiceDetailsProperty{
//   			ClientId: jsii.String("clientId"),
//   			TenantId: jsii.String("tenantId"),
//   			WebIdentityRoleArn: jsii.String("webIdentityRoleArn"),
//   			WebIdentityTokenAudiences: &[]*string{
//   				jsii.String("webIdentityTokenAudiences"),
//   			},
//   		},
//   		Dynatrace: &DynatraceServiceDetailsProperty{
//   			AccountUrn: jsii.String("accountUrn"),
//   			AuthorizationConfig: &DynatraceAuthorizationConfigProperty{
//   				OAuthClientCredentials: &OAuthClientDetailsProperty{
//   					ClientId: jsii.String("clientId"),
//   					ClientName: jsii.String("clientName"),
//   					ClientSecret: jsii.String("clientSecret"),
//   					ExchangeParameters: exchangeParameters,
//   				},
//   			},
//   		},
//   		GitHub: &GitHubDetailsProperty{
//   			AppVerification: &GitHubAppVerificationDetailsProperty{
//   				AppVariant: jsii.String("appVariant"),
//   				OrganizationName: jsii.String("organizationName"),
//   				TargetUrl: jsii.String("targetUrl"),
//   				TokenValue: jsii.String("tokenValue"),
//   			},
//   			DirectAccess: &GitHubPatDetailsProperty{
//   				OrganizationName: jsii.String("organizationName"),
//   				TargetUrl: jsii.String("targetUrl"),
//   				TokenValue: jsii.String("tokenValue"),
//   			},
//   		},
//   		GitLab: &GitLabDetailsProperty{
//   			GroupId: jsii.String("groupId"),
//   			TargetUrl: jsii.String("targetUrl"),
//   			TokenType: jsii.String("tokenType"),
//   			TokenValue: jsii.String("tokenValue"),
//   		},
//   		McpServer: &MCPServerDetailsProperty{
//   			AuthorizationConfig: &MCPServerAuthorizationConfigProperty{
//   				ApiKey: &ApiKeyDetailsProperty{
//   					ApiKeyHeader: jsii.String("apiKeyHeader"),
//   					ApiKeyName: jsii.String("apiKeyName"),
//   					ApiKeyValue: jsii.String("apiKeyValue"),
//   				},
//   				BearerToken: &BearerTokenDetailsProperty{
//   					AuthorizationHeader: jsii.String("authorizationHeader"),
//   					TokenName: jsii.String("tokenName"),
//   					TokenValue: jsii.String("tokenValue"),
//   				},
//   				OAuthClientCredentials: &MCPServerOAuthClientCredentialsConfigProperty{
//   					ClientId: jsii.String("clientId"),
//   					ClientName: jsii.String("clientName"),
//   					ClientSecret: jsii.String("clientSecret"),
//   					ExchangeParameters: exchangeParameters,
//   					ExchangeUrl: jsii.String("exchangeUrl"),
//   					Scopes: &[]*string{
//   						jsii.String("scopes"),
//   					},
//   				},
//   			},
//   			Description: jsii.String("description"),
//   			Endpoint: jsii.String("endpoint"),
//   			Name: jsii.String("name"),
//   		},
//   		McpServerGrafana: &MCPServerGrafanaDetailsProperty{
//   			AuthorizationConfig: &MCPServerGrafanaAuthorizationConfigProperty{
//   				BearerToken: &BearerTokenDetailsProperty{
//   					AuthorizationHeader: jsii.String("authorizationHeader"),
//   					TokenName: jsii.String("tokenName"),
//   					TokenValue: jsii.String("tokenValue"),
//   				},
//   			},
//   			Description: jsii.String("description"),
//   			Endpoint: jsii.String("endpoint"),
//   			Name: jsii.String("name"),
//   		},
//   		McpServerNewRelic: &NewRelicServiceDetailsProperty{
//   			AuthorizationConfig: &NewRelicAuthorizationConfigProperty{
//   				ApiKey: &NewRelicApiKeyConfigProperty{
//   					AccountId: jsii.String("accountId"),
//   					AlertPolicyIds: &[]*string{
//   						jsii.String("alertPolicyIds"),
//   					},
//   					ApiKey: jsii.String("apiKey"),
//   					ApplicationIds: &[]*string{
//   						jsii.String("applicationIds"),
//   					},
//   					EntityGuids: &[]*string{
//   						jsii.String("entityGuids"),
//   					},
//   					Region: jsii.String("region"),
//   				},
//   			},
//   		},
//   		McpServerSigV4: &MCPServerSigV4DetailsProperty{
//   			AuthorizationConfig: &MCPServerSigV4AuthorizationConfigProperty{
//   				CustomHeaders: map[string]*string{
//   					"customHeadersKey": jsii.String("customHeaders"),
//   				},
//   				McpRoleArn: jsii.String("mcpRoleArn"),
//   				Region: jsii.String("region"),
//   				RoleArn: jsii.String("roleArn"),
//   				Service: jsii.String("service"),
//   			},
//   			Description: jsii.String("description"),
//   			Endpoint: jsii.String("endpoint"),
//   			Name: jsii.String("name"),
//   		},
//   		McpServerSplunk: &MCPServerSplunkDetailsProperty{
//   			AuthorizationConfig: &MCPServerSplunkAuthorizationConfigProperty{
//   				BearerToken: &BearerTokenDetailsProperty{
//   					AuthorizationHeader: jsii.String("authorizationHeader"),
//   					TokenName: jsii.String("tokenName"),
//   					TokenValue: jsii.String("tokenValue"),
//   				},
//   			},
//   			Description: jsii.String("description"),
//   			Endpoint: jsii.String("endpoint"),
//   			Name: jsii.String("name"),
//   		},
//   		PagerDuty: &PagerDutyDetailsProperty{
//   			AuthorizationConfig: &PagerDutyAuthorizationConfigProperty{
//   				OAuthClientCredentials: &OAuthClientDetailsProperty{
//   					ClientId: jsii.String("clientId"),
//   					ClientName: jsii.String("clientName"),
//   					ClientSecret: jsii.String("clientSecret"),
//   					ExchangeParameters: exchangeParameters,
//   				},
//   			},
//   			Scopes: &[]*string{
//   				jsii.String("scopes"),
//   			},
//   		},
//   		ServiceNow: &ServiceNowServiceDetailsProperty{
//   			AuthorizationConfig: &ServiceNowAuthorizationConfigProperty{
//   				OAuthClientCredentials: &OAuthClientDetailsProperty{
//   					ClientId: jsii.String("clientId"),
//   					ClientName: jsii.String("clientName"),
//   					ClientSecret: jsii.String("clientSecret"),
//   					ExchangeParameters: exchangeParameters,
//   				},
//   			},
//   			InstanceUrl: jsii.String("instanceUrl"),
//   		},
//   	},
//   	ServiceType: jsii.String("serviceType"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TargetUrlPrivateConnectionName: jsii.String("targetUrlPrivateConnectionName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-service.html
//
type CfnServiceMixinProps struct {
	// The name of the private connection to use for OAuth token exchange requests only.
	//
	// Cannot be specified when PrivateConnectionName is provided.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-service.html#cfn-devopsagent-service-exchangeurlprivateconnectionname
	//
	ExchangeUrlPrivateConnectionName *string `field:"optional" json:"exchangeUrlPrivateConnectionName" yaml:"exchangeUrlPrivateConnectionName"`
	// The ARN of the KMS key to use for encryption.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-service.html#cfn-devopsagent-service-kmskeyarn
	//
	KmsKeyArn *string `field:"optional" json:"kmsKeyArn" yaml:"kmsKeyArn"`
	// The display name for the service registration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-service.html#cfn-devopsagent-service-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The name of the private connection to use for VPC connectivity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-service.html#cfn-devopsagent-service-privateconnectionname
	//
	PrivateConnectionName *string `field:"optional" json:"privateConnectionName" yaml:"privateConnectionName"`
	// Service-specific configuration details - MCPServerSigV4 supports in-place updates;
	//
	// GitLab (TokenValue), MCPServer (ApiKey or BearerToken credential rotation), MCPServerNewRelic (ApiKey rotation), and MCPServerGrafana (BearerToken rotation) support in-place credential rotation; all other service types and fields, including GitHub, require replacement when modified.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-service.html#cfn-devopsagent-service-servicedetails
	//
	ServiceDetails interface{} `field:"optional" json:"serviceDetails" yaml:"serviceDetails"`
	// The type of service being registered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-service.html#cfn-devopsagent-service-servicetype
	//
	ServiceType *string `field:"optional" json:"serviceType" yaml:"serviceType"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-service.html#cfn-devopsagent-service-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The name of the private connection to use for API calls (target URL) only.
	//
	// Cannot be specified when PrivateConnectionName is provided.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-devopsagent-service.html#cfn-devopsagent-service-targeturlprivateconnectionname
	//
	TargetUrlPrivateConnectionName *string `field:"optional" json:"targetUrlPrivateConnectionName" yaml:"targetUrlPrivateConnectionName"`
}

