package awsworkspacesweb

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnUserSettingsPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   const cfnUserSettingsMixinProps: workspacesweb.CfnUserSettingsMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html
//
type CfnUserSettingsMixinProps struct {
	// The additional encryption context of the user settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-additionalencryptioncontext
	//
	AdditionalEncryptionContext interface{} `field:"optional" json:"additionalEncryptionContext" yaml:"additionalEncryptionContext"`
	// The branding configuration that customizes the appearance of the web portal for end users.
	//
	// This includes a custom logo, favicon, wallpaper, localized strings, color theme, and an optional terms of service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-brandingconfiguration
	//
	BrandingConfiguration interface{} `field:"optional" json:"brandingConfiguration" yaml:"brandingConfiguration"`
	// The configuration that specifies which cookies should be synchronized from the end user's local browser to the remote browser.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-cookiesynchronizationconfiguration
	//
	CookieSynchronizationConfiguration interface{} `field:"optional" json:"cookieSynchronizationConfiguration" yaml:"cookieSynchronizationConfiguration"`
	// Specifies whether the user can copy text from the streaming session to the local device.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-copyallowed
	//
	CopyAllowed *string `field:"optional" json:"copyAllowed" yaml:"copyAllowed"`
	// The customer managed key used to encrypt sensitive information in the user settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-customermanagedkey
	//
	CustomerManagedKey *string `field:"optional" json:"customerManagedKey" yaml:"customerManagedKey"`
	// Specifies whether the user can use deep links that open automatically when connecting to a session.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-deeplinkallowed
	//
	DeepLinkAllowed *string `field:"optional" json:"deepLinkAllowed" yaml:"deepLinkAllowed"`
	// The amount of time that a streaming session remains active after users disconnect.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-disconnecttimeoutinminutes
	//
	DisconnectTimeoutInMinutes *float64 `field:"optional" json:"disconnectTimeoutInMinutes" yaml:"disconnectTimeoutInMinutes"`
	// Specifies whether the user can download files from the streaming session to the local device.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-downloadallowed
	//
	DownloadAllowed *string `field:"optional" json:"downloadAllowed" yaml:"downloadAllowed"`
	// The amount of time that users can be idle (inactive) before they are disconnected from their streaming session and the disconnect timeout interval begins.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-idledisconnecttimeoutinminutes
	//
	IdleDisconnectTimeoutInMinutes *float64 `field:"optional" json:"idleDisconnectTimeoutInMinutes" yaml:"idleDisconnectTimeoutInMinutes"`
	// Specifies whether the user can paste text from the local device to the streaming session.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-pasteallowed
	//
	PasteAllowed *string `field:"optional" json:"pasteAllowed" yaml:"pasteAllowed"`
	// Specifies whether the user can print to the local device.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-printallowed
	//
	PrintAllowed *string `field:"optional" json:"printAllowed" yaml:"printAllowed"`
	// The tags to add to the user settings resource.
	//
	// A tag is a key-value pair.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The configuration of the toolbar.
	//
	// This allows administrators to select the toolbar type and visual mode, set maximum display resolution for sessions, and choose which items are visible to end users during their sessions. If administrators do not modify these settings, end users retain control over their toolbar preferences.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-toolbarconfiguration
	//
	ToolbarConfiguration interface{} `field:"optional" json:"toolbarConfiguration" yaml:"toolbarConfiguration"`
	// Specifies whether the user can upload files from the local device to the streaming session.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-uploadallowed
	//
	UploadAllowed *string `field:"optional" json:"uploadAllowed" yaml:"uploadAllowed"`
	// Specifies whether the user can use WebAuthn redirection for passwordless login to websites within the streaming session.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-usersettings.html#cfn-workspacesweb-usersettings-webauthnallowed
	//
	WebAuthnAllowed *string `field:"optional" json:"webAuthnAllowed" yaml:"webAuthnAllowed"`
}

