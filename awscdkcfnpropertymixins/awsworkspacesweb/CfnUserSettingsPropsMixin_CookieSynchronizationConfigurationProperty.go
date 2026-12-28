package awsworkspacesweb


// The configuration that specifies which cookies should be synchronized from the end user's local browser to the remote browser.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   const cookieSynchronizationConfigurationProperty: workspacesweb.CfnUserSettingsPropsMixin.CookieSynchronizationConfigurationProperty = {
//     allowlist: [{
//       domain: 'domain',
//       name: 'name',
//       path: 'path',
//     }],
//     blocklist: [{
//       domain: 'domain',
//       name: 'name',
//       path: 'path',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-usersettings-cookiesynchronizationconfiguration.html
//
type CfnUserSettingsPropsMixin_CookieSynchronizationConfigurationProperty struct {
	// The list of cookie specifications that are allowed to be synchronized to the remote browser.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-usersettings-cookiesynchronizationconfiguration.html#cfn-workspacesweb-usersettings-cookiesynchronizationconfiguration-allowlist
	//
	Allowlist interface{} `field:"optional" json:"allowlist" yaml:"allowlist"`
	// The list of cookie specifications that are blocked from being synchronized to the remote browser.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-usersettings-cookiesynchronizationconfiguration.html#cfn-workspacesweb-usersettings-cookiesynchronizationconfiguration-blocklist
	//
	Blocklist interface{} `field:"optional" json:"blocklist" yaml:"blocklist"`
}

