package awsapigateway

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsapigateway/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::ApiGateway::Authorizer` resource creates an authorization layer that API Gateway activates for methods that have authorization enabled.
//
// API Gateway activates the authorizer when a client calls those methods.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnAuthorizerPropsMixin := awscdkcfnpropertymixins.Aws_apigateway.NewCfnAuthorizerPropsMixin(&CfnAuthorizerMixinProps{
//   	AuthorizerCredentials: jsii.String("authorizerCredentials"),
//   	AuthorizerResultTtlInSeconds: jsii.Number(123),
//   	AuthorizerUri: jsii.String("authorizerUri"),
//   	AuthType: jsii.String("authType"),
//   	IdentitySource: jsii.String("identitySource"),
//   	IdentityValidationExpression: jsii.String("identityValidationExpression"),
//   	JwtConfiguration: &JwtConfigurationProperty{
//   		DefaultAlgorithms: &[]*string{
//   			jsii.String("defaultAlgorithms"),
//   		},
//   		Issuers: &[]interface{}{
//   			&JwtIssuerProperty{
//   				AdditionalClaims: &[]interface{}{
//   					&JwtAdditionalClaimProperty{
//   						ClaimName: jsii.String("claimName"),
//   						ExpectedValues: &[]*string{
//   							jsii.String("expectedValues"),
//   						},
//   						Format: jsii.String("format"),
//   						Required: jsii.Boolean(false),
//   					},
//   				},
//   				Audiences: &[]*string{
//   					jsii.String("audiences"),
//   				},
//   				Issuer: jsii.String("issuer"),
//   			},
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	ProviderArns: &[]interface{}{
//   		jsii.String("providerArns"),
//   	},
//   	RestApiId: jsii.String("restApiId"),
//   	Type: jsii.String("type"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apigateway-authorizer.html
//
type CfnAuthorizerPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAuthorizerMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAuthorizerPropsMixin
type jsiiProxy_CfnAuthorizerPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAuthorizerPropsMixin) Props() *CfnAuthorizerMixinProps {
	var returns *CfnAuthorizerMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAuthorizerPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ApiGateway::Authorizer`.
func NewCfnAuthorizerPropsMixin(props *CfnAuthorizerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAuthorizerPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAuthorizerPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAuthorizerPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apigateway.CfnAuthorizerPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ApiGateway::Authorizer`.
func NewCfnAuthorizerPropsMixin_Override(c CfnAuthorizerPropsMixin, props *CfnAuthorizerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apigateway.CfnAuthorizerPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAuthorizerPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAuthorizerPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_apigateway.CfnAuthorizerPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAuthorizerPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_apigateway.CfnAuthorizerPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAuthorizerPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAuthorizerPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

