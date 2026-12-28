package awssynthetics


// The canary's retry configuration information.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_synthetics as synthetics } from '@aws-cdk/cfn-property-mixins';
//   const retryConfigProperty: synthetics.CfnCanaryPropsMixin.RetryConfigProperty = {
//     maxRetries: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-synthetics-canary-retryconfig.html
//
type CfnCanaryPropsMixin_RetryConfigProperty struct {
	// The maximum number of retries.
	//
	// The value must be less than or equal to two.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-synthetics-canary-retryconfig.html#cfn-synthetics-canary-retryconfig-maxretries
	//
	MaxRetries *float64 `field:"optional" json:"maxRetries" yaml:"maxRetries"`
}

