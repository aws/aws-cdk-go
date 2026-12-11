package awsagentregistry

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsagentregistry/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Definition of AWS::AgentRegistry::Registry Resource Type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnRegistryPropsMixin := awscdkcfnpropertymixins.Aws_agentregistry.NewCfnRegistryPropsMixin(&CfnRegistryMixinProps{
//   	ApprovalConfiguration: &ApprovalConfigurationProperty{
//   		AutoApprovalRules: &[]*string{
//   			jsii.String("autoApprovalRules"),
//   		},
//   	},
//   	AuthorizerType: jsii.String("authorizerType"),
//   	AutoDetectionEnabled: jsii.Boolean(false),
//   	AutoDetectionScope: jsii.String("autoDetectionScope"),
//   	CustomMetadataSchemaConfiguration: &CustomMetadataSchemaConfigurationProperty{
//   		DefaultSchema: jsii.String("defaultSchema"),
//   		RecordTypeSchemaOverrides: &[]interface{}{
//   			&RecordTypeSchemaOverrideProperty{
//   				RecordType: jsii.String("recordType"),
//   				Schema: jsii.String("schema"),
//   			},
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	DiscoveryConfiguration: &DiscoveryConfigurationProperty{
//   		AuthorizerConfiguration: &AuthorizerConfigurationProperty{
//   			CustomJwtAuthorizer: &CustomJWTAuthorizerConfigurationProperty{
//   				AllowedAudience: &[]*string{
//   					jsii.String("allowedAudience"),
//   				},
//   				AllowedClients: &[]*string{
//   					jsii.String("allowedClients"),
//   				},
//   				AllowedScopes: &[]*string{
//   					jsii.String("allowedScopes"),
//   				},
//   				CustomClaims: &[]interface{}{
//   					&CustomClaimValidationTypeProperty{
//   						AuthorizingClaimMatchValue: &AuthorizingClaimMatchValueTypeProperty{
//   							ClaimMatchOperator: jsii.String("claimMatchOperator"),
//   							ClaimMatchValue: &ClaimMatchValueTypeProperty{
//   								MatchValueString: jsii.String("matchValueString"),
//   								MatchValueStringList: &[]*string{
//   									jsii.String("matchValueStringList"),
//   								},
//   							},
//   						},
//   						InboundTokenClaimName: jsii.String("inboundTokenClaimName"),
//   						InboundTokenClaimValueType: jsii.String("inboundTokenClaimValueType"),
//   					},
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   		},
//   	},
//   	EncryptionConfiguration: &EncryptionConfigurationProperty{
//   		KmsKeyArn: jsii.String("kmsKeyArn"),
//   	},
//   	Name: jsii.String("name"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-agentregistry-registry.html
//
type CfnRegistryPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnRegistryMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnRegistryPropsMixin
type jsiiProxy_CfnRegistryPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnRegistryPropsMixin) Props() *CfnRegistryMixinProps {
	var returns *CfnRegistryMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRegistryPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::AgentRegistry::Registry`.
func NewCfnRegistryPropsMixin(props *CfnRegistryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnRegistryPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnRegistryPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnRegistryPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_agentregistry.CfnRegistryPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::AgentRegistry::Registry`.
func NewCfnRegistryPropsMixin_Override(c CfnRegistryPropsMixin, props *CfnRegistryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_agentregistry.CfnRegistryPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnRegistryPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRegistryPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_agentregistry.CfnRegistryPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnRegistryPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_agentregistry.CfnRegistryPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnRegistryPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnRegistryPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

