package awssecurityhub


// Properties for CfnConfigurationPolicyPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const cfnConfigurationPolicyMixinProps: securityhub.CfnConfigurationPolicyMixinProps = {
//     configurationPolicy: {
//       securityHub: {
//         enabledStandardIdentifiers: ['enabledStandardIdentifiers'],
//         securityControlsConfiguration: {
//           disabledSecurityControlIdentifiers: ['disabledSecurityControlIdentifiers'],
//           enabledSecurityControlIdentifiers: ['enabledSecurityControlIdentifiers'],
//           securityControlCustomParameters: [{
//             parameters: {
//               parametersKey: {
//                 value: {
//                   boolean: false,
//                   double: 123,
//                   enum: 'enum',
//                   enumList: ['enumList'],
//                   integer: 123,
//                   integerList: [123],
//                   string: 'string',
//                   stringList: ['stringList'],
//                 },
//                 valueType: 'valueType',
//               },
//             },
//             securityControlId: 'securityControlId',
//           }],
//         },
//         serviceEnabled: false,
//       },
//     },
//     description: 'description',
//     name: 'name',
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-configurationpolicy.html
//
type CfnConfigurationPolicyMixinProps struct {
	// An object that defines how AWS Security Hub CSPM is configured.
	//
	// It includes whether Security Hub CSPM is enabled or disabled, a list of enabled security standards, a list of enabled or disabled security controls, and a list of custom parameter values for specified controls. If you provide a list of security controls that are enabled in the configuration policy, Security Hub CSPM disables all other controls (including newly released controls). If you provide a list of security controls that are disabled in the configuration policy, Security Hub CSPM enables all other controls (including newly released controls).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-configurationpolicy.html#cfn-securityhub-configurationpolicy-configurationpolicy
	//
	ConfigurationPolicy interface{} `field:"optional" json:"configurationPolicy" yaml:"configurationPolicy"`
	// The description of the configuration policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-configurationpolicy.html#cfn-securityhub-configurationpolicy-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The name of the configuration policy.
	//
	// Alphanumeric characters and the following ASCII characters are permitted: `-, ., !, *, /` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-configurationpolicy.html#cfn-securityhub-configurationpolicy-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// User-defined tags associated with a configuration policy.
	//
	// For more information, see [Tagging AWS Security Hub CSPM resources](https://docs.aws.amazon.com/securityhub/latest/userguide/tagging-resources.html) in the *Security Hub CSPM user guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-configurationpolicy.html#cfn-securityhub-configurationpolicy-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

