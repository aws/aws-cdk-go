package awsinspectorv2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsinspectorv2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a code security integration with a source code repository provider.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnCodeSecurityIntegrationPropsMixin := awscdkcfnpropertymixins.Aws_inspectorv2.NewCfnCodeSecurityIntegrationPropsMixin(&CfnCodeSecurityIntegrationMixinProps{
//   	CreateIntegrationDetails: &CreateDetailsProperty{
//   		GithubEnterprise: &CreateGitHubEnterpriseIntegrationDetailProperty{
//   			InstanceUrl: jsii.String("instanceUrl"),
//   			VpcConfiguration: &CodeSecurityIntegrationVpcConfigurationProperty{
//   				CodeConnectionsHostArn: jsii.String("codeConnectionsHostArn"),
//   				SecurityGroups: &[]*string{
//   					jsii.String("securityGroups"),
//   				},
//   				SubnetIds: &[]*string{
//   					jsii.String("subnetIds"),
//   				},
//   				TlsCertificate: jsii.String("tlsCertificate"),
//   				VpcEndpointId: jsii.String("vpcEndpointId"),
//   				VpcId: jsii.String("vpcId"),
//   			},
//   		},
//   		GitlabSelfManaged: &CreateGitLabSelfManagedIntegrationDetailProperty{
//   			AccessToken: jsii.String("accessToken"),
//   			InstanceUrl: jsii.String("instanceUrl"),
//   			VpcConfiguration: &CodeSecurityIntegrationVpcConfigurationProperty{
//   				CodeConnectionsHostArn: jsii.String("codeConnectionsHostArn"),
//   				SecurityGroups: &[]*string{
//   					jsii.String("securityGroups"),
//   				},
//   				SubnetIds: &[]*string{
//   					jsii.String("subnetIds"),
//   				},
//   				TlsCertificate: jsii.String("tlsCertificate"),
//   				VpcEndpointId: jsii.String("vpcEndpointId"),
//   				VpcId: jsii.String("vpcId"),
//   			},
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   	Type: jsii.String("type"),
//   	UpdateIntegrationDetails: &UpdateDetailsProperty{
//   		Github: &UpdateGitHubIntegrationDetailProperty{
//   			Code: jsii.String("code"),
//   			InstallationId: jsii.String("installationId"),
//   			StateToken: jsii.String("stateToken"),
//   		},
//   		GithubEnterpriseServer: &UpdateGitHubEnterpriseServerIntegrationDetailProperty{
//   			AppInstallation: &UpdateGitHubEnterpriseServerAppInstallationDetailProperty{
//   				Code: jsii.String("code"),
//   				InstallationId: jsii.String("installationId"),
//   				StateToken: jsii.String("stateToken"),
//   			},
//   			AppRegistration: &GitHubEnterpriseServerAppRegistrationDetailProperty{
//   				ManifestCode: jsii.String("manifestCode"),
//   			},
//   		},
//   		GitlabSelfManaged: &UpdateGitLabSelfManagedIntegrationDetailProperty{
//   			AuthCode: jsii.String("authCode"),
//   			StateToken: jsii.String("stateToken"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-codesecurityintegration.html
//
type CfnCodeSecurityIntegrationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCodeSecurityIntegrationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCodeSecurityIntegrationPropsMixin
type jsiiProxy_CfnCodeSecurityIntegrationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCodeSecurityIntegrationPropsMixin) Props() *CfnCodeSecurityIntegrationMixinProps {
	var returns *CfnCodeSecurityIntegrationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCodeSecurityIntegrationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::InspectorV2::CodeSecurityIntegration`.
func NewCfnCodeSecurityIntegrationPropsMixin(props *CfnCodeSecurityIntegrationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCodeSecurityIntegrationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCodeSecurityIntegrationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCodeSecurityIntegrationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCodeSecurityIntegrationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::InspectorV2::CodeSecurityIntegration`.
func NewCfnCodeSecurityIntegrationPropsMixin_Override(c CfnCodeSecurityIntegrationPropsMixin, props *CfnCodeSecurityIntegrationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCodeSecurityIntegrationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCodeSecurityIntegrationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCodeSecurityIntegrationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCodeSecurityIntegrationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCodeSecurityIntegrationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCodeSecurityIntegrationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCodeSecurityIntegrationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCodeSecurityIntegrationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

