package awsvpclattice


// Describes the codes to use when checking for a successful response from a target for health checks.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   const matcherProperty: vpclattice.CfnTargetGroupPropsMixin.MatcherProperty = {
//     httpCode: 'httpCode',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-targetgroup-matcher.html
//
type CfnTargetGroupPropsMixin_MatcherProperty struct {
	// The HTTP code to use when checking for a successful response from a target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-targetgroup-matcher.html#cfn-vpclattice-targetgroup-matcher-httpcode
	//
	HttpCode *string `field:"optional" json:"httpCode" yaml:"httpCode"`
}

