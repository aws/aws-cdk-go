package awssagemaker


// Limits the requests per second that the endpoint accepts from other AWS Regions.
//
// The limit is MaxCrossRegionPercentPerEndpoint percent of MaxInvocationsPerSecondPerInstance multiplied by the number of InService instances, shared by all production variants and inference components of the endpoint. Requests from the endpoint's own Region are not counted. Not supported with serverless variants or AsyncInferenceConfig. If you don't specify it, requests from other Regions are not limited.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const crossRegionTrafficConfigProperty: sagemaker.CfnEndpointConfigPropsMixin.CrossRegionTrafficConfigProperty = {
//     maxCrossRegionPercentPerEndpoint: 123,
//     maxInvocationsPerSecondPerInstance: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-crossregiontrafficconfig.html
//
type CfnEndpointConfigPropsMixin_CrossRegionTrafficConfigProperty struct {
	// The percentage of the endpoint's capacity (MaxInvocationsPerSecondPerInstance multiplied by the number of InService instances) that requests from other Regions can use.
	//
	// Valid values are 1 to 100.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-crossregiontrafficconfig.html#cfn-sagemaker-endpointconfig-crossregiontrafficconfig-maxcrossregionpercentperendpoint
	//
	MaxCrossRegionPercentPerEndpoint *float64 `field:"optional" json:"maxCrossRegionPercentPerEndpoint" yaml:"maxCrossRegionPercentPerEndpoint"`
	// The number of invocations per second that one InService instance can serve, used to size the limit on requests from other Regions.
	//
	// One value applies to every production variant, whatever its instance type. Valid values are 1 to 10000.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-crossregiontrafficconfig.html#cfn-sagemaker-endpointconfig-crossregiontrafficconfig-maxinvocationspersecondperinstance
	//
	MaxInvocationsPerSecondPerInstance *float64 `field:"optional" json:"maxInvocationsPerSecondPerInstance" yaml:"maxInvocationsPerSecondPerInstance"`
}

