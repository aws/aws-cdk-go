package awsrolesanywhere


// A single mapping entry for each supported specifier or sub-field.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rolesanywhere as rolesanywhere } from '@aws-cdk/cfn-property-mixins';
//   const mappingRuleProperty: rolesanywhere.CfnProfilePropsMixin.MappingRuleProperty = {
//     specifier: 'specifier',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rolesanywhere-profile-mappingrule.html
//
type CfnProfilePropsMixin_MappingRuleProperty struct {
	// Specifier within a certificate field, such as CN, OU, or UID from the Subject field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rolesanywhere-profile-mappingrule.html#cfn-rolesanywhere-profile-mappingrule-specifier
	//
	Specifier *string `field:"optional" json:"specifier" yaml:"specifier"`
}

