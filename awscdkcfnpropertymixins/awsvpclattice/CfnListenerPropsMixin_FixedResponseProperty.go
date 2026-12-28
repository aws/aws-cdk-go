package awsvpclattice


// Describes an action that returns a custom HTTP response.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   const fixedResponseProperty: vpclattice.CfnListenerPropsMixin.FixedResponseProperty = {
//     statusCode: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-listener-fixedresponse.html
//
type CfnListenerPropsMixin_FixedResponseProperty struct {
	// The HTTP response code.
	//
	// Only `404` and `500` status codes are supported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-listener-fixedresponse.html#cfn-vpclattice-listener-fixedresponse-statuscode
	//
	StatusCode *float64 `field:"optional" json:"statusCode" yaml:"statusCode"`
}

