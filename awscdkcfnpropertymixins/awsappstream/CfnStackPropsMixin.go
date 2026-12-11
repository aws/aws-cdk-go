package awsappstream

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsappstream/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::AppStream::Stack` resource creates a stack to start streaming applications to Amazon AppStream 2.0 users. A stack consists of an associated fleet, user access policies, and storage configurations.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnStackPropsMixin := awscdkcfnpropertymixins.Aws_appstream.NewCfnStackPropsMixin(&CfnStackMixinProps{
//   	AccessEndpoints: &[]interface{}{
//   		&AccessEndpointProperty{
//   			EndpointType: jsii.String("endpointType"),
//   			VpceId: jsii.String("vpceId"),
//   		},
//   	},
//   	AgentAccessConfig: &AgentAccessConfigProperty{
//   		KmsKeyArn: jsii.String("kmsKeyArn"),
//   		ReplaySessionEnabled: jsii.Boolean(false),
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
//   	ApplicationSettings: &ApplicationSettingsProperty{
//   		Enabled: jsii.Boolean(false),
//   		SettingsGroup: jsii.String("settingsGroup"),
//   	},
//   	AttributesToDelete: &[]*string{
//   		jsii.String("attributesToDelete"),
//   	},
//   	ContentRedirection: &ContentRedirectionProperty{
//   		HostToClient: &UrlRedirectionConfigProperty{
//   			AllowedUrls: &[]*string{
//   				jsii.String("allowedUrls"),
//   			},
//   			DeniedUrls: &[]*string{
//   				jsii.String("deniedUrls"),
//   			},
//   			Enabled: jsii.Boolean(false),
//   		},
//   	},
//   	DeleteStorageConnectors: jsii.Boolean(false),
//   	Description: jsii.String("description"),
//   	DisplayName: jsii.String("displayName"),
//   	EmbedHostDomains: &[]*string{
//   		jsii.String("embedHostDomains"),
//   	},
//   	FeedbackUrl: jsii.String("feedbackUrl"),
//   	Name: jsii.String("name"),
//   	RedirectUrl: jsii.String("redirectUrl"),
//   	StorageConnectorAuthentication: jsii.String("storageConnectorAuthentication"),
//   	StorageConnectors: &[]interface{}{
//   		&StorageConnectorProperty{
//   			ConnectorType: jsii.String("connectorType"),
//   			Domains: &[]*string{
//   				jsii.String("domains"),
//   			},
//   			ResourceIdentifier: jsii.String("resourceIdentifier"),
//   		},
//   	},
//   	StreamingExperienceSettings: &StreamingExperienceSettingsProperty{
//   		PreferredProtocol: jsii.String("preferredProtocol"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	UserSettings: &[]interface{}{
//   		&UserSettingProperty{
//   			Action: jsii.String("action"),
//   			MaximumLength: jsii.Number(123),
//   			Permission: jsii.String("permission"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-appstream-stack.html
//
type CfnStackPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnStackMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnStackPropsMixin
type jsiiProxy_CfnStackPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnStackPropsMixin) Props() *CfnStackMixinProps {
	var returns *CfnStackMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnStackPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::AppStream::Stack`.
func NewCfnStackPropsMixin(props *CfnStackMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStackPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStackPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStackPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_appstream.CfnStackPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::AppStream::Stack`.
func NewCfnStackPropsMixin_Override(c CfnStackPropsMixin, props *CfnStackMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_appstream.CfnStackPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnStackPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnStackPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_appstream.CfnStackPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnStackPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_appstream.CfnStackPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnStackPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnStackPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

