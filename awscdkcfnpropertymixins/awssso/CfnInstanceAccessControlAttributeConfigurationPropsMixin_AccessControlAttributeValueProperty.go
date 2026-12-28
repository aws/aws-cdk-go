package awssso


// The value used for mapping a specified attribute to an identity source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sso as sso } from '@aws-cdk/cfn-property-mixins';
//   const accessControlAttributeValueProperty: sso.CfnInstanceAccessControlAttributeConfigurationPropsMixin.AccessControlAttributeValueProperty = {
//     source: ['source'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-instanceaccesscontrolattributeconfiguration-accesscontrolattributevalue.html
//
type CfnInstanceAccessControlAttributeConfigurationPropsMixin_AccessControlAttributeValueProperty struct {
	// The identity source to use when mapping a specified attribute to  .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-instanceaccesscontrolattributeconfiguration-accesscontrolattributevalue.html#cfn-sso-instanceaccesscontrolattributeconfiguration-accesscontrolattributevalue-source
	//
	Source *[]*string `field:"optional" json:"source" yaml:"source"`
}

