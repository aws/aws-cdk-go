package awsses


// The union type representing the allowed types for the left hand side of a string condition.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const ingressStringToEvaluateProperty: ses.CfnMailManagerTrafficPolicyPropsMixin.IngressStringToEvaluateProperty = {
//     analysis: {
//       analyzer: 'analyzer',
//       resultField: 'resultField',
//     },
//     attribute: 'attribute',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressstringtoevaluate.html
//
type CfnMailManagerTrafficPolicyPropsMixin_IngressStringToEvaluateProperty struct {
	// The structure type for a string condition stating the Add On ARN and its returned value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressstringtoevaluate.html#cfn-ses-mailmanagertrafficpolicy-ingressstringtoevaluate-analysis
	//
	Analysis interface{} `field:"optional" json:"analysis" yaml:"analysis"`
	// The enum type representing the allowed attribute types for a string condition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressstringtoevaluate.html#cfn-ses-mailmanagertrafficpolicy-ingressstringtoevaluate-attribute
	//
	Attribute *string `field:"optional" json:"attribute" yaml:"attribute"`
}

