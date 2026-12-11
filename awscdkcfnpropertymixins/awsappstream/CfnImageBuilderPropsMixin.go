package awsappstream

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsappstream/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::AppStream::ImageBuilder` resource creates an image builder for Amazon AppStream 2.0. An image builder is a virtual machine that is used to create an image.
//
// The initial state of the image builder is `PENDING` . When it is ready, the state is `RUNNING` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnImageBuilderPropsMixin := awscdkcfnpropertymixins.Aws_appstream.NewCfnImageBuilderPropsMixin(&CfnImageBuilderMixinProps{
//   	AccessEndpoints: &[]interface{}{
//   		&AccessEndpointProperty{
//   			EndpointType: jsii.String("endpointType"),
//   			VpceId: jsii.String("vpceId"),
//   		},
//   	},
//   	AgentAccessConfig: &AgentAccessConfigProperty{
//   		S3BucketArn: jsii.String("s3BucketArn"),
//   		ScreenImageFormat: jsii.String("screenImageFormat"),
//   		ScreenResolution: jsii.String("screenResolution"),
//   		ScreenshotsUploadEnabled: jsii.Boolean(false),
//   		Settings: &[]interface{}{
//   			&AgentAccessSettingProperty{
//   				AgentAction: jsii.String("agentAction"),
//   				Permission: jsii.String("permission"),
//   			},
//   		},
//   		UserControlMode: jsii.String("userControlMode"),
//   	},
//   	AppstreamAgentVersion: jsii.String("appstreamAgentVersion"),
//   	Description: jsii.String("description"),
//   	DisableImdsv1: jsii.Boolean(false),
//   	DisplayName: jsii.String("displayName"),
//   	DomainJoinInfo: &DomainJoinInfoProperty{
//   		DirectoryName: jsii.String("directoryName"),
//   		OrganizationalUnitDistinguishedName: jsii.String("organizationalUnitDistinguishedName"),
//   	},
//   	EnableDefaultInternetAccess: jsii.Boolean(false),
//   	IamRoleArn: jsii.String("iamRoleArn"),
//   	ImageArn: jsii.String("imageArn"),
//   	ImageName: jsii.String("imageName"),
//   	InstanceType: jsii.String("instanceType"),
//   	Name: jsii.String("name"),
//   	RootVolumeConfig: &VolumeConfigProperty{
//   		VolumeSizeInGb: jsii.Number(123),
//   	},
//   	SoftwaresToInstall: &[]*string{
//   		jsii.String("softwaresToInstall"),
//   	},
//   	SoftwaresToUninstall: &[]*string{
//   		jsii.String("softwaresToUninstall"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	VpcConfig: &VpcConfigProperty{
//   		SecurityGroupIds: &[]*string{
//   			jsii.String("securityGroupIds"),
//   		},
//   		SubnetIds: &[]*string{
//   			jsii.String("subnetIds"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-appstream-imagebuilder.html
//
type CfnImageBuilderPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnImageBuilderMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnImageBuilderPropsMixin
type jsiiProxy_CfnImageBuilderPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnImageBuilderPropsMixin) Props() *CfnImageBuilderMixinProps {
	var returns *CfnImageBuilderMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnImageBuilderPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::AppStream::ImageBuilder`.
func NewCfnImageBuilderPropsMixin(props *CfnImageBuilderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnImageBuilderPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnImageBuilderPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnImageBuilderPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_appstream.CfnImageBuilderPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::AppStream::ImageBuilder`.
func NewCfnImageBuilderPropsMixin_Override(c CfnImageBuilderPropsMixin, props *CfnImageBuilderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_appstream.CfnImageBuilderPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnImageBuilderPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnImageBuilderPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_appstream.CfnImageBuilderPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnImageBuilderPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_appstream.CfnImageBuilderPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnImageBuilderPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnImageBuilderPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

