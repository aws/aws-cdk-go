package awsworkspacesweb

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsworkspacesweb/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// This resource specifies user settings that can be associated with a web portal.
//
// Once associated with a web portal, user settings control how users can transfer data between a streaming session and the their local devices.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnUserSettingsPropsMixin = new workspacesweb.CfnUserSettingsPropsMixin({
//     additionalEncryptionContext: {
//       additionalEncryptionContextKey: 'additionalEncryptionContext',
//     },
//     brandingConfiguration: {
//       colorTheme: 'colorTheme',
//       favicon: 'favicon',
//       faviconMetadata: {
//         fileExtension: 'fileExtension',
//         lastUploadTimestamp: 'lastUploadTimestamp',
//         mimeType: 'mimeType',
//       },
//       localizedStrings: {
//         localizedStringsKey: {
//           browserTabTitle: 'browserTabTitle',
//           contactButtonText: 'contactButtonText',
//           contactLink: 'contactLink',
//           loadingText: 'loadingText',
//           loginButtonText: 'loginButtonText',
//           loginDescription: 'loginDescription',
//           loginTitle: 'loginTitle',
//           welcomeText: 'welcomeText',
//         },
//       },
//       logo: 'logo',
//       logoMetadata: {
//         fileExtension: 'fileExtension',
//         lastUploadTimestamp: 'lastUploadTimestamp',
//         mimeType: 'mimeType',
//       },
//       termsOfService: 'termsOfService',
//       wallpaper: 'wallpaper',
//       wallpaperMetadata: {
//         fileExtension: 'fileExtension',
//         lastUploadTimestamp: 'lastUploadTimestamp',
//         mimeType: 'mimeType',
//       },
//     },
//     cookieSynchronizationConfiguration: {
//       allowlist: [{
//         domain: 'domain',
//         name: 'name',
//         path: 'path',
//       }],
//       blocklist: [{
//         domain: 'domain',
//         name: 'name',
//         path: 'path',
//       }],
//     },
//     copyAllowed: 'copyAllowed',
//     customerManagedKey: 'customerManagedKey',
//     deepLinkAllowed: 'deepLinkAllowed',
//     disconnectTimeoutInMinutes: 123,
//     downloadAllowed: 'downloadAllowed',
//     idleDisconnectTimeoutInMinutes: 123,
//     pasteAllowed: 'pasteAllowed',
//     printAllowed: 'printAllowed',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     toolbarConfiguration: {
//       hiddenToolbarItems: ['hiddenToolbarItems'],
//       maxDisplayResolution: 'maxDisplayResolution',
//       toolbarType: 'toolbarType',
//       visualMode: 'visualMode',
//     },
//     uploadAllowed: 'uploadAllowed',
//     webAuthnAllowed: 'webAuthnAllowed',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html
//
type CfnUserSettingsPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnUserSettingsMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnUserSettingsPropsMixin
type jsiiProxy_CfnUserSettingsPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnUserSettingsPropsMixin) Props() *CfnUserSettingsMixinProps {
	var returns *CfnUserSettingsMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnUserSettingsPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::WorkSpacesWeb::UserSettings`.
func NewCfnUserSettingsPropsMixin(props *CfnUserSettingsMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnUserSettingsPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnUserSettingsPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnUserSettingsPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_workspacesweb.CfnUserSettingsPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::WorkSpacesWeb::UserSettings`.
func NewCfnUserSettingsPropsMixin_Override(c CfnUserSettingsPropsMixin, props *CfnUserSettingsMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_workspacesweb.CfnUserSettingsPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnUserSettingsPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnUserSettingsPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_workspacesweb.CfnUserSettingsPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnUserSettingsPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_workspacesweb.CfnUserSettingsPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnUserSettingsPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnUserSettingsPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

