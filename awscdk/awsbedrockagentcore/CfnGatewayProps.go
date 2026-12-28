package awsbedrockagentcore


// Properties for defining a `CfnGateway`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnGatewayProps := &CfnGatewayProps{
//   	AuthorizerType: jsii.String("authorizerType"),
//   	Name: jsii.String("name"),
//   	RoleArn: jsii.String("roleArn"),
//
//   	// the properties below are optional
//   	AuthorizerConfiguration: &AuthorizerConfigurationProperty{
//   		CustomJwtAuthorizer: &CustomJWTAuthorizerConfigurationProperty{
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//
//   			// the properties below are optional
//   			AdvertisedScopeMapping: map[string]*string{
//   				"advertisedScopeMappingKey": jsii.String("advertisedScopeMapping"),
//   			},
//   			AllowedAudience: &[]*string{
//   				jsii.String("allowedAudience"),
//   			},
//   			AllowedClients: &[]*string{
//   				jsii.String("allowedClients"),
//   			},
//   			AllowedScopes: &[]*string{
//   				jsii.String("allowedScopes"),
//   			},
//   			CertificateConfigurations: &[]interface{}{
//   				&CertificateConfigurationProperty{
//   					S3: &S3CertificateConfigurationProperty{
//   						Uri: jsii.String("uri"),
//
//   						// the properties below are optional
//   						BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   					},
//   					SecretsManager: &SecretsManagerCertificateConfigurationProperty{
//   						SecretArn: jsii.String("secretArn"),
//   					},
//   				},
//   			},
//   			CustomClaims: &[]interface{}{
//   				&CustomClaimValidationTypeProperty{
//   					AuthorizingClaimMatchValue: &AuthorizingClaimMatchValueTypeProperty{
//   						ClaimMatchOperator: jsii.String("claimMatchOperator"),
//   						ClaimMatchValue: &ClaimMatchValueTypeProperty{
//   							MatchValueString: jsii.String("matchValueString"),
//   							MatchValueStringList: &[]*string{
//   								jsii.String("matchValueStringList"),
//   							},
//   						},
//   					},
//   					InboundTokenClaimName: jsii.String("inboundTokenClaimName"),
//   					InboundTokenClaimValueType: jsii.String("inboundTokenClaimValueType"),
//   				},
//   			},
//   			PrivateEndpoint: &PrivateEndpointProperty{
//   				ManagedVpcResource: &ManagedVpcResourceProperty{
//   					EndpointIpAddressType: jsii.String("endpointIpAddressType"),
//   					SubnetIds: &[]*string{
//   						jsii.String("subnetIds"),
//   					},
//   					VpcIdentifier: jsii.String("vpcIdentifier"),
//
//   					// the properties below are optional
//   					RoutingDomain: jsii.String("routingDomain"),
//   					SecurityGroupIds: &[]*string{
//   						jsii.String("securityGroupIds"),
//   					},
//   					Tags: map[string]*string{
//   						"tagsKey": jsii.String("tags"),
//   					},
//   				},
//   				SelfManagedLatticeResource: &SelfManagedLatticeResourceProperty{
//   					ResourceConfigurationIdentifier: jsii.String("resourceConfigurationIdentifier"),
//   				},
//   			},
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	DomainOverride: &DomainOverrideProperty{
//   		DefaultDomain: jsii.String("defaultDomain"),
//
//   		// the properties below are optional
//   		AlternateDomains: &[]*string{
//   			jsii.String("alternateDomains"),
//   		},
//   	},
//   	ExceptionLevel: jsii.String("exceptionLevel"),
//   	InterceptorConfigurations: &[]interface{}{
//   		&GatewayInterceptorConfigurationProperty{
//   			InterceptionPoints: &[]*string{
//   				jsii.String("interceptionPoints"),
//   			},
//   			Interceptor: &InterceptorConfigurationProperty{
//   				Lambda: &LambdaInterceptorConfigurationProperty{
//   					Arn: jsii.String("arn"),
//   				},
//   			},
//
//   			// the properties below are optional
//   			InputConfiguration: &InterceptorInputConfigurationProperty{
//   				PassRequestHeaders: jsii.Boolean(false),
//
//   				// the properties below are optional
//   				PayloadFilter: &InterceptorPayloadFilterProperty{
//   					Exclude: &[]interface{}{
//   						&InterceptorPayloadExclusionSelectorProperty{
//   							Field: jsii.String("field"),
//   						},
//   					},
//   				},
//   			},
//   			ResponseInterceptionMode: jsii.String("responseInterceptionMode"),
//   			ResponseStreamingConfiguration: &ResponseStreamingConfigurationProperty{
//   				MaxEventsPerInvocation: jsii.Number(123),
//   			},
//   		},
//   	},
//   	KmsKeyArn: jsii.String("kmsKeyArn"),
//   	PolicyEngineConfiguration: &GatewayPolicyEngineConfigurationProperty{
//   		Arn: jsii.String("arn"),
//   		Mode: jsii.String("mode"),
//   	},
//   	ProtocolConfiguration: &GatewayProtocolConfigurationProperty{
//   		Mcp: &MCPGatewayConfigurationProperty{
//   			DisableMcpListToolsPagination: jsii.Boolean(false),
//   			Instructions: jsii.String("instructions"),
//   			SearchType: jsii.String("searchType"),
//   			SessionConfiguration: &SessionConfigurationProperty{
//   				SessionTimeoutInSeconds: jsii.Number(123),
//   			},
//   			StreamingConfiguration: &StreamingConfigurationProperty{
//   				EnableResponseStreaming: jsii.Boolean(false),
//   			},
//   			SupportedVersions: &[]*string{
//   				jsii.String("supportedVersions"),
//   			},
//   		},
//   	},
//   	ProtocolType: jsii.String("protocolType"),
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   	WafConfiguration: &WafConfigurationProperty{
//   		FailureMode: jsii.String("failureMode"),
//   	},
//   	WorkloadIdentityTemplateArn: jsii.String("workloadIdentityTemplateArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html
//
type CfnGatewayProps struct {
	// The authorizer type for the gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-authorizertype
	//
	AuthorizerType *string `field:"required" json:"authorizerType" yaml:"authorizerType"`
	// The name for the gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-rolearn
	//
	RoleArn *string `field:"required" json:"roleArn" yaml:"roleArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-authorizerconfiguration
	//
	AuthorizerConfiguration interface{} `field:"optional" json:"authorizerConfiguration" yaml:"authorizerConfiguration"`
	// The description for the gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-domainoverride
	//
	DomainOverride interface{} `field:"optional" json:"domainOverride" yaml:"domainOverride"`
	// The exception level for the gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-exceptionlevel
	//
	ExceptionLevel *string `field:"optional" json:"exceptionLevel" yaml:"exceptionLevel"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-interceptorconfigurations
	//
	InterceptorConfigurations interface{} `field:"optional" json:"interceptorConfigurations" yaml:"interceptorConfigurations"`
	// The KMS key ARN for the gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-kmskeyarn
	//
	KmsKeyArn *string `field:"optional" json:"kmsKeyArn" yaml:"kmsKeyArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-policyengineconfiguration
	//
	PolicyEngineConfiguration interface{} `field:"optional" json:"policyEngineConfiguration" yaml:"policyEngineConfiguration"`
	// The protocol configuration for the gateway target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-protocolconfiguration
	//
	ProtocolConfiguration interface{} `field:"optional" json:"protocolConfiguration" yaml:"protocolConfiguration"`
	// The protocol type for the gateway target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-protocoltype
	//
	ProtocolType *string `field:"optional" json:"protocolType" yaml:"protocolType"`
	// The tags for the gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-wafconfiguration
	//
	WafConfiguration interface{} `field:"optional" json:"wafConfiguration" yaml:"wafConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gateway.html#cfn-bedrockagentcore-gateway-workloadidentitytemplatearn
	//
	WorkloadIdentityTemplateArn *string `field:"optional" json:"workloadIdentityTemplateArn" yaml:"workloadIdentityTemplateArn"`
}

