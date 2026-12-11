package awsapiportal

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsapiportal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::APIPortal::Portal.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var none interface{}
//
//   cfnPortalPropsMixin := awscdkcfnpropertymixins.Aws_apiportal.NewCfnPortalPropsMixin(&CfnPortalMixinProps{
//   	Authorization: &AuthorizationProperty{
//   		AuthorizationConfig: &AuthorizationConfigProperty{
//   			CognitoConfig: &CognitoConfigProperty{
//   				AppClientId: jsii.String("appClientId"),
//   				UserPoolArn: jsii.String("userPoolArn"),
//   				UserPoolDomain: jsii.String("userPoolDomain"),
//   			},
//   			None: none,
//   		},
//   		FineGrainedAccessControl: jsii.String("fineGrainedAccessControl"),
//   	},
//   	EndpointConfiguration: &EndpointConfigurationProperty{
//   		AcmManaged: &ACMManagedProperty{
//   			CertificateArn: jsii.String("certificateArn"),
//   			DomainName: jsii.String("domainName"),
//   		},
//   		CertificateArn: jsii.String("certificateArn"),
//   		DomainName: jsii.String("domainName"),
//   		None: none,
//   		PortalDefaultDomainName: jsii.String("portalDefaultDomainName"),
//   		PortalDomainHostedZoneId: jsii.String("portalDomainHostedZoneId"),
//   	},
//   	IncludedProductArns: &[]*string{
//   		jsii.String("includedProductArns"),
//   	},
//   	LogoUri: jsii.String("logoUri"),
//   	PortalContent: &PortalContentProperty{
//   		Description: jsii.String("description"),
//   		DisplayName: jsii.String("displayName"),
//   		Theme: &PortalThemeProperty{
//   			CustomColors: &CustomColorsProperty{
//   				AccentColor: jsii.String("accentColor"),
//   				BackgroundColor: jsii.String("backgroundColor"),
//   				ErrorValidationColor: jsii.String("errorValidationColor"),
//   				HeaderColor: jsii.String("headerColor"),
//   				NavigationColor: jsii.String("navigationColor"),
//   				TextColor: jsii.String("textColor"),
//   			},
//   			LogoUploadedAt: jsii.String("logoUploadedAt"),
//   		},
//   	},
//   	RumAppMonitorName: jsii.String("rumAppMonitorName"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html
//
type CfnPortalPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnPortalMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnPortalPropsMixin
type jsiiProxy_CfnPortalPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnPortalPropsMixin) Props() *CfnPortalMixinProps {
	var returns *CfnPortalMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortalPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::APIPortal::Portal`.
func NewCfnPortalPropsMixin(props *CfnPortalMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnPortalPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnPortalPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnPortalPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnPortalPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::APIPortal::Portal`.
func NewCfnPortalPropsMixin_Override(c CfnPortalPropsMixin, props *CfnPortalMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnPortalPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnPortalPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnPortalPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnPortalPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnPortalPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnPortalPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnPortalPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnPortalPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

