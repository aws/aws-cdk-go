package awsbedrockagentcore

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsbedrockagentcore/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsbedrockagentcore"
	"github.com/aws/constructs-go/constructs/v10"
)

// After creating a gateway, you can add targets, which define the tools that your gateway will host.
//
// For more information about adding gateway targets, see [Add targets to an existing gateway](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway-building-adding-targets.html) .
//
// See the *Properties* section below for descriptions of both the required and optional properties.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var parameterValues interface{}
//   var schemaDefinitionProperty_ SchemaDefinitionProperty
//
//   cfnGatewayTarget := awscdk.Aws_bedrockagentcore.NewCfnGatewayTarget(this, jsii.String("MyCfnGatewayTarget"), &CfnGatewayTargetProps{
//   	TargetConfiguration: &TargetConfigurationProperty{
//   		Http: &HttpTargetConfigurationProperty{
//   			AgentcoreRuntime: &RuntimeTargetConfigurationProperty{
//   				Arn: jsii.String("arn"),
//
//   				// the properties below are optional
//   				Qualifier: jsii.String("qualifier"),
//   				Schema: &HttpApiSchemaConfigurationProperty{
//   					Source: &ApiSchemaConfigurationProperty{
//   						InlinePayload: jsii.String("inlinePayload"),
//   						S3: &S3ConfigurationProperty{
//   							BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   							Uri: jsii.String("uri"),
//   						},
//   					},
//   				},
//   			},
//   			Connector: &HttpConnectorTargetConfigurationProperty{
//   				Source: &HttpConnectorSourceProperty{
//   					ConnectorId: jsii.String("connectorId"),
//   				},
//
//   				// the properties below are optional
//   				Parameters: map[string]*string{
//   					"parametersKey": jsii.String("parameters"),
//   				},
//   			},
//   			Passthrough: &PassthroughTargetConfigurationProperty{
//   				Endpoint: jsii.String("endpoint"),
//   				ProtocolType: jsii.String("protocolType"),
//
//   				// the properties below are optional
//   				Schema: &HttpApiSchemaConfigurationProperty{
//   					Source: &ApiSchemaConfigurationProperty{
//   						InlinePayload: jsii.String("inlinePayload"),
//   						S3: &S3ConfigurationProperty{
//   							BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   							Uri: jsii.String("uri"),
//   						},
//   					},
//   				},
//   				StickinessConfiguration: &StickinessConfigurationProperty{
//   					Identifier: jsii.String("identifier"),
//
//   					// the properties below are optional
//   					Timeout: jsii.Number(123),
//   				},
//   			},
//   		},
//   		Inference: &InferenceTargetConfigurationProperty{
//   			Connector: &InferenceConnectorTargetConfigurationProperty{
//   				Source: &InferenceConnectorSourceProperty{
//   					ConnectorId: jsii.String("connectorId"),
//   				},
//   			},
//   			Provider: &InferenceProviderTargetConfigurationProperty{
//   				Endpoint: jsii.String("endpoint"),
//
//   				// the properties below are optional
//   				ModelMapping: &ModelMappingProperty{
//   					ProviderPrefix: &ProviderPrefixProperty{
//   						Separator: jsii.String("separator"),
//   						Strip: jsii.Boolean(false),
//   					},
//   				},
//   				Operations: &[]interface{}{
//   					&InferenceOperationConfigurationProperty{
//   						Path: jsii.String("path"),
//
//   						// the properties below are optional
//   						Models: &[]interface{}{
//   							&ModelEntryProperty{
//   								Model: jsii.String("model"),
//   							},
//   						},
//   						ProviderPath: jsii.String("providerPath"),
//   					},
//   				},
//   			},
//   		},
//   		Mcp: &McpTargetConfigurationProperty{
//   			ApiGateway: &ApiGatewayTargetConfigurationProperty{
//   				ApiGatewayToolConfiguration: &ApiGatewayToolConfigurationProperty{
//   					ToolFilters: &[]interface{}{
//   						&ApiGatewayToolFilterProperty{
//   							FilterPath: jsii.String("filterPath"),
//   							Methods: &[]*string{
//   								jsii.String("methods"),
//   							},
//   						},
//   					},
//
//   					// the properties below are optional
//   					ToolOverrides: &[]interface{}{
//   						&ApiGatewayToolOverrideProperty{
//   							Method: jsii.String("method"),
//   							Name: jsii.String("name"),
//   							Path: jsii.String("path"),
//
//   							// the properties below are optional
//   							Description: jsii.String("description"),
//   						},
//   					},
//   				},
//   				RestApiId: jsii.String("restApiId"),
//   				Stage: jsii.String("stage"),
//   			},
//   			Connector: &ConnectorTargetConfigurationProperty{
//   				Source: &ConnectorSourceProperty{
//   					ConnectorId: jsii.String("connectorId"),
//   				},
//
//   				// the properties below are optional
//   				Configurations: &[]interface{}{
//   					&ConnectorConfigurationProperty{
//   						Name: jsii.String("name"),
//
//   						// the properties below are optional
//   						Description: jsii.String("description"),
//   						ParameterOverrides: &[]interface{}{
//   							&ConnectorParameterOverrideProperty{
//   								Path: jsii.String("path"),
//
//   								// the properties below are optional
//   								Description: jsii.String("description"),
//   								Visible: jsii.Boolean(false),
//   							},
//   						},
//   						ParameterValues: parameterValues,
//   					},
//   				},
//   				Enabled: &[]*string{
//   					jsii.String("enabled"),
//   				},
//   			},
//   			Lambda: &McpLambdaTargetConfigurationProperty{
//   				LambdaArn: jsii.String("lambdaArn"),
//   				ToolSchema: &ToolSchemaProperty{
//   					InlinePayload: &[]interface{}{
//   						&ToolDefinitionProperty{
//   							Description: jsii.String("description"),
//   							InputSchema: &SchemaDefinitionProperty{
//   								Type: jsii.String("type"),
//
//   								// the properties below are optional
//   								Description: jsii.String("description"),
//   								Items: schemaDefinitionProperty_,
//   								Properties: map[string]interface{}{
//   									"propertiesKey": schemaDefinitionProperty_,
//   								},
//   								Required: &[]*string{
//   									jsii.String("required"),
//   								},
//   							},
//   							Name: jsii.String("name"),
//
//   							// the properties below are optional
//   							OutputSchema: &SchemaDefinitionProperty{
//   								Type: jsii.String("type"),
//
//   								// the properties below are optional
//   								Description: jsii.String("description"),
//   								Items: schemaDefinitionProperty_,
//   								Properties: map[string]interface{}{
//   									"propertiesKey": schemaDefinitionProperty_,
//   								},
//   								Required: &[]*string{
//   									jsii.String("required"),
//   								},
//   							},
//   						},
//   					},
//   					S3: &S3ConfigurationProperty{
//   						BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   						Uri: jsii.String("uri"),
//   					},
//   				},
//   			},
//   			McpServer: &McpServerTargetConfigurationProperty{
//   				Endpoint: jsii.String("endpoint"),
//
//   				// the properties below are optional
//   				ListingMode: jsii.String("listingMode"),
//   				McpToolSchema: &McpToolSchemaConfigurationProperty{
//   					InlinePayload: jsii.String("inlinePayload"),
//   					S3: &S3ConfigurationProperty{
//   						BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   						Uri: jsii.String("uri"),
//   					},
//   				},
//   				ResourcePriority: jsii.Number(123),
//   			},
//   			OpenApiSchema: &ApiSchemaConfigurationProperty{
//   				InlinePayload: jsii.String("inlinePayload"),
//   				S3: &S3ConfigurationProperty{
//   					BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   					Uri: jsii.String("uri"),
//   				},
//   			},
//   			SmithyModel: &ApiSchemaConfigurationProperty{
//   				InlinePayload: jsii.String("inlinePayload"),
//   				S3: &S3ConfigurationProperty{
//   					BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   					Uri: jsii.String("uri"),
//   				},
//   			},
//   		},
//   	},
//
//   	// the properties below are optional
//   	CertificateConfigurations: &[]interface{}{
//   		&CertificateConfigurationProperty{
//   			S3: &S3CertificateConfigurationProperty{
//   				Uri: jsii.String("uri"),
//
//   				// the properties below are optional
//   				BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   			},
//   			SecretsManager: &SecretsManagerCertificateConfigurationProperty{
//   				SecretArn: jsii.String("secretArn"),
//   			},
//   		},
//   	},
//   	CredentialProviderConfigurations: &[]interface{}{
//   		&CredentialProviderConfigurationProperty{
//   			CredentialProviderType: jsii.String("credentialProviderType"),
//
//   			// the properties below are optional
//   			CredentialProvider: &CredentialProviderProperty{
//   				ApiKeyCredentialProvider: &ApiKeyCredentialProviderProperty{
//   					ProviderArn: jsii.String("providerArn"),
//
//   					// the properties below are optional
//   					CredentialLocation: jsii.String("credentialLocation"),
//   					CredentialParameterName: jsii.String("credentialParameterName"),
//   					CredentialPrefix: jsii.String("credentialPrefix"),
//   				},
//   				IamCredentialProvider: &IamCredentialProviderProperty{
//   					Service: jsii.String("service"),
//
//   					// the properties below are optional
//   					Region: jsii.String("region"),
//   				},
//   				OauthCredentialProvider: &OAuthCredentialProviderProperty{
//   					ProviderArn: jsii.String("providerArn"),
//   					Scopes: &[]*string{
//   						jsii.String("scopes"),
//   					},
//
//   					// the properties below are optional
//   					CustomParameters: map[string]*string{
//   						"customParametersKey": jsii.String("customParameters"),
//   					},
//   					DefaultReturnUrl: jsii.String("defaultReturnUrl"),
//   					GrantType: jsii.String("grantType"),
//   				},
//   				SvidCredentialProvider: &SvidCredentialProviderProperty{
//   					Audiences: &[]*string{
//   						jsii.String("audiences"),
//   					},
//   					SigningAlgorithm: jsii.String("signingAlgorithm"),
//   				},
//   			},
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	GatewayIdentifier: jsii.String("gatewayIdentifier"),
//   	MetadataConfiguration: &MetadataConfigurationProperty{
//   		AllowedQueryParameters: &[]*string{
//   			jsii.String("allowedQueryParameters"),
//   		},
//   		AllowedRequestHeaders: &[]*string{
//   			jsii.String("allowedRequestHeaders"),
//   		},
//   		AllowedResponseHeaders: &[]*string{
//   			jsii.String("allowedResponseHeaders"),
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	PrivateEndpoint: &PrivateEndpointProperty{
//   		ManagedVpcResource: &ManagedVpcResourceProperty{
//   			EndpointIpAddressType: jsii.String("endpointIpAddressType"),
//   			SubnetIds: &[]*string{
//   				jsii.String("subnetIds"),
//   			},
//   			VpcIdentifier: jsii.String("vpcIdentifier"),
//
//   			// the properties below are optional
//   			RoutingDomain: jsii.String("routingDomain"),
//   			SecurityGroupIds: &[]*string{
//   				jsii.String("securityGroupIds"),
//   			},
//   			Tags: map[string]*string{
//   				"tagsKey": jsii.String("tags"),
//   			},
//   		},
//   		SelfManagedLatticeResource: &SelfManagedLatticeResourceProperty{
//   			ResourceConfigurationIdentifier: jsii.String("resourceConfigurationIdentifier"),
//   		},
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-gatewaytarget.html
//
type CfnGatewayTarget interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsbedrockagentcore.IGatewayTargetRef
	AttrAuthorizationData() awscdk.IResolvable
	// The date and time at which the gateway target was created.
	AttrCreatedAt() *string
	AttrGatewayArn() *string
	AttrLastSynchronizedAt() *string
	AttrPrivateEndpointManagedResources() awscdk.IResolvable
	AttrProtocolType() *string
	// The status for the gateway target.
	AttrStatus() *string
	// The status reasons for the gateway target.
	AttrStatusReasons() *[]*string
	// The target ID for the gateway target.
	AttrTargetId() *string
	// The time at which the resource was updated.
	AttrUpdatedAt() *string
	CertificateConfigurations() interface{}
	SetCertificateConfigurations(val interface{})
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	// The OAuth credential provider configuration.
	CredentialProviderConfigurations() interface{}
	SetCredentialProviderConfigurations(val interface{})
	// The description for the gateway target.
	Description() *string
	SetDescription(val *string)
	Env() *interfaces.ResourceEnvironment
	// The gateway ID for the gateway target.
	GatewayIdentifier() *string
	SetGatewayIdentifier(val *string)
	// A reference to a GatewayTarget resource.
	GatewayTargetRef() *interfacesawsbedrockagentcore.GatewayTargetReference
	// The logical ID for this CloudFormation stack element.
	//
	// The logical ID of the element
	// is calculated from the path of the resource node in the construct tree.
	//
	// To override this value, use `overrideLogicalId(newLogicalId)`.
	//
	// Returns: the logical ID as a stringified token. This value will only get
	// resolved during synthesis.
	LogicalId() *string
	MetadataConfiguration() interface{}
	SetMetadataConfiguration(val interface{})
	// The name for the gateway target.
	Name() *string
	SetName(val *string)
	// The tree node.
	Node() constructs.Node
	PrivateEndpoint() interface{}
	SetPrivateEndpoint(val interface{})
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// The target configuration for the Smithy model target.
	TargetConfiguration() interface{}
	SetTargetConfiguration(val interface{})
	// Deprecated.
	// Deprecated: use `updatedProperties`
	//
	// Return properties modified after initiation
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperites() *map[string]interface{}
	// Return properties modified after initiation.
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperties() *map[string]interface{}
	// Syntactic sugar for `addOverride(path, undefined)`.
	AddDeletionOverride(path *string)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This method has been renamed to `addResourceDependency` to more clearly
	// set it apart from `construct.node.addDependency`. See the documentation
	// of that function for more details.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependency(target awscdk.CfnResource)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method has been renamed to `addResourceDependency`, which makes it
	// more clear that this method operates at a different level from the
	// construct-level `construct.node.addDependency()` mechanism.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependsOn(target awscdk.CfnResource)
	// Add a value to the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	AddMetadata(key *string, value interface{})
	// Adds an override to the synthesized CloudFormation resource.
	//
	// To add a
	// property override, either use `addPropertyOverride` or prefix `path` with
	// "Properties." (i.e. `Properties.TopicName`).
	//
	// If the override is nested, separate each nested level using a dot (.) in the path parameter.
	// If there is an array as part of the nesting, specify the index in the path.
	//
	// To include a literal `.` in the property name, prefix with a `\`. In most
	// programming languages you will need to write this as `"\\."` because the
	// `\` itself will need to be escaped.
	//
	// For example,
	// ```typescript
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.0.Projection.NonKeyAttributes', ['myattribute']);
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.1.ProjectionType', 'INCLUDE');
	// ```
	// would add the overrides
	// ```json
	// "Properties": {
	//   "GlobalSecondaryIndexes": [
	//     {
	//       "Projection": {
	//         "NonKeyAttributes": [ "myattribute" ]
	//         ...
	//       }
	//       ...
	//     },
	//     {
	//       "ProjectionType": "INCLUDE"
	//       ...
	//     },
	//   ]
	//   ...
	// }
	// ```
	//
	// The `value` argument to `addOverride` will not be processed or translated
	// in any way. Pass raw JSON values in here with the correct capitalization
	// for CloudFormation. If you pass CDK classes or structs, they will be
	// rendered with lowercased key names, and CloudFormation will reject the
	// template.
	AddOverride(path *string, value interface{})
	// Adds an override that deletes the value of a property from the resource definition.
	AddPropertyDeletionOverride(propertyPath *string)
	// Adds an override to a resource property.
	//
	// Syntactic sugar for `addOverride("Properties.<...>", value)`.
	AddPropertyOverride(propertyPath *string, value interface{})
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method only adds dependencies between L1 resources. If you are
	// looking for a generic construct-to-construct dependency mechanism that works
	// for all constructs including L2s, use `construct.node.addDependency` instead.
	AddResourceDependency(target awscdk.CfnResource, reason *string)
	// Sets the cross-stack reference strength for this resource.
	//
	// When set, any cross-stack reference to this resource will use the specified
	// strength instead of the global default from the consuming stack's context.
	ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength)
	// Sets the deletion policy of the resource based on the removal policy specified.
	//
	// The Removal Policy controls what happens to this resource when it stops
	// being managed by CloudFormation, either because you've removed it from the
	// CDK application or because you've made a change that requires the resource
	// to be replaced.
	//
	// The resource can be deleted (`RemovalPolicy.DESTROY`), or left in your AWS
	// account for data recovery and cleanup later (`RemovalPolicy.RETAIN`). In some
	// cases, a snapshot can be taken of the resource prior to deletion
	// (`RemovalPolicy.SNAPSHOT`). A list of resources that support this policy
	// can be found in the following link:.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-attribute-deletionpolicy.html#aws-attribute-deletionpolicy-options
	//
	ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions)
	CfnPropertyName(cdkPropertyName *string) *string
	// Returns a token for an runtime attribute of this resource.
	//
	// Ideally, use generated attribute accessors (e.g. `resource.arn`), but this can be used for future compatibility
	// in case there is no generated attribute.
	GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference
	// Retrieve a value value from the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	GetMetadata(key *string) interface{}
	// Examines the CloudFormation resource and discloses attributes.
	Inspect(inspector awscdk.TreeInspector)
	// Retrieves an array of resources and stacks this resource depends on.
	//
	// For resources depended on directly, returns the `CfnResource` object. For
	// dependencies on other stacks, returns the `Stack` object. The order of the
	// array is not guaranteed.
	ObtainDependencies() *[]interface{}
	// Overrides the auto-generated logical ID with a specific ID.
	OverrideLogicalId(newLogicalId *string)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	// Deprecated: Use `removeResourceDependency` instead.
	RemoveDependency(target awscdk.CfnResource)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	RemoveResourceDependency(target awscdk.CfnResource)
	RenderProperties(props *map[string]interface{}) *map[string]interface{}
	// Replaces one dependency with another.
	ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource)
	// Can be overridden by subclasses to determine if this resource will be rendered into the cloudformation template.
	//
	// Returns: `true` if the resource should be included or `false` is the resource
	// should be omitted.
	ShouldSynthesize() *bool
	// Returns a string representation of this construct.
	//
	// Returns: a string representation of this resource.
	ToString() *string
	ValidateProperties(_properties interface{})
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for CfnGatewayTarget
type jsiiProxy_CfnGatewayTarget struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsbedrockagentcoreIGatewayTargetRef
}

func (j *jsiiProxy_CfnGatewayTarget) AttrAuthorizationData() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrAuthorizationData",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) AttrCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) AttrGatewayArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrGatewayArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) AttrLastSynchronizedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrLastSynchronizedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) AttrPrivateEndpointManagedResources() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrPrivateEndpointManagedResources",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) AttrProtocolType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrProtocolType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) AttrStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) AttrStatusReasons() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"attrStatusReasons",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) AttrTargetId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrTargetId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) AttrUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) CertificateConfigurations() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"certificateConfigurations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) CredentialProviderConfigurations() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"credentialProviderConfigurations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) GatewayIdentifier() *string {
	var returns *string
	_jsii_.Get(
		j,
		"gatewayIdentifier",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) GatewayTargetRef() *interfacesawsbedrockagentcore.GatewayTargetReference {
	var returns *interfacesawsbedrockagentcore.GatewayTargetReference
	_jsii_.Get(
		j,
		"gatewayTargetRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) MetadataConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"metadataConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) PrivateEndpoint() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"privateEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) TargetConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"targetConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGatewayTarget) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}


// Create a new `AWS::BedrockAgentCore::GatewayTarget`.
func NewCfnGatewayTarget(scope constructs.Construct, id *string, props *CfnGatewayTargetProps) CfnGatewayTarget {
	_init_.Initialize()

	if err := validateNewCfnGatewayTargetParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnGatewayTarget{}

	_jsii_.Create(
		"aws-cdk-lib.aws_bedrockagentcore.CfnGatewayTarget",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::BedrockAgentCore::GatewayTarget`.
func NewCfnGatewayTarget_Override(c CfnGatewayTarget, scope constructs.Construct, id *string, props *CfnGatewayTargetProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_bedrockagentcore.CfnGatewayTarget",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnGatewayTarget)SetCertificateConfigurations(val interface{}) {
	if err := j.validateSetCertificateConfigurationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"certificateConfigurations",
		val,
	)
}

func (j *jsiiProxy_CfnGatewayTarget)SetCredentialProviderConfigurations(val interface{}) {
	if err := j.validateSetCredentialProviderConfigurationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"credentialProviderConfigurations",
		val,
	)
}

func (j *jsiiProxy_CfnGatewayTarget)SetDescription(val *string) {
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_CfnGatewayTarget)SetGatewayIdentifier(val *string) {
	_jsii_.Set(
		j,
		"gatewayIdentifier",
		val,
	)
}

func (j *jsiiProxy_CfnGatewayTarget)SetMetadataConfiguration(val interface{}) {
	if err := j.validateSetMetadataConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"metadataConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnGatewayTarget)SetName(val *string) {
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_CfnGatewayTarget)SetPrivateEndpoint(val interface{}) {
	if err := j.validateSetPrivateEndpointParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"privateEndpoint",
		val,
	)
}

func (j *jsiiProxy_CfnGatewayTarget)SetTargetConfiguration(val interface{}) {
	if err := j.validateSetTargetConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"targetConfiguration",
		val,
	)
}

// Returns `true` if a construct is a stack element (i.e. part of the synthesized cloudformation template).
//
// Uses duck-typing instead of `instanceof` to allow stack elements from different
// versions of this library to be included in the same stack.
//
// Returns: The construct as a stack element or undefined if it is not a stack element.
func CfnGatewayTarget_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnGatewayTarget_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnGatewayTarget",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnGatewayTarget.
func CfnGatewayTarget_IsCfnGatewayTarget(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnGatewayTarget_IsCfnGatewayTargetParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnGatewayTarget",
		"isCfnGatewayTarget",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnGatewayTarget_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnGatewayTarget_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnGatewayTarget",
		"isCfnResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func CfnGatewayTarget_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnGatewayTarget_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_bedrockagentcore.CfnGatewayTarget",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnGatewayTarget_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_bedrockagentcore.CfnGatewayTarget",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnGatewayTarget) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) CfnPropertyName(cdkPropertyName *string) *string {
	if err := c.validateCfnPropertyNameParameters(cdkPropertyName); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		c,
		"cfnPropertyName",
		[]interface{}{cdkPropertyName},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGatewayTarget) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
	if err := c.validateGetAttParameters(attributeName); err != nil {
		panic(err)
	}
	var returns awscdk.Reference

	_jsii_.Invoke(
		c,
		"getAtt",
		[]interface{}{attributeName, typeHint},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGatewayTarget) GetMetadata(key *string) interface{} {
	if err := c.validateGetMetadataParameters(key); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		c,
		"getMetadata",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGatewayTarget) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGatewayTarget) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
	if err := c.validateRenderPropertiesParameters(props); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"renderProperties",
		[]interface{}{props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGatewayTarget) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGatewayTarget) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnGatewayTarget) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnGatewayTarget) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		c,
		"with",
		args,
		&returns,
	)

	return returns
}

