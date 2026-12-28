package awsworkspacesweb


// The IP rules of the IP access settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   const ipRuleProperty: workspacesweb.CfnIpAccessSettingsPropsMixin.IpRuleProperty = {
//     description: 'description',
//     ipRange: 'ipRange',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-ipaccesssettings-iprule.html
//
type CfnIpAccessSettingsPropsMixin_IpRuleProperty struct {
	// The description of the IP rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-ipaccesssettings-iprule.html#cfn-workspacesweb-ipaccesssettings-iprule-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The IP range of the IP rule.
	//
	// This can either be a single IP address or a range using CIDR notation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-ipaccesssettings-iprule.html#cfn-workspacesweb-ipaccesssettings-iprule-iprange
	//
	IpRange *string `field:"optional" json:"ipRange" yaml:"ipRange"`
}

