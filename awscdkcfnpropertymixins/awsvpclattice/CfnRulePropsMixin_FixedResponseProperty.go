package awsvpclattice


// Describes an action that returns a custom HTTP response.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   const fixedResponseProperty: vpclattice.CfnRulePropsMixin.FixedResponseProperty = {
//     statusCode: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-rule-fixedresponse.html
//
type CfnRulePropsMixin_FixedResponseProperty struct {
	// The HTTP response code.
	//
	// Only `404` and `500` status codes are supported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-rule-fixedresponse.html#cfn-vpclattice-rule-fixedresponse-statuscode
	//
	StatusCode *float64 `field:"optional" json:"statusCode" yaml:"statusCode"`
}

