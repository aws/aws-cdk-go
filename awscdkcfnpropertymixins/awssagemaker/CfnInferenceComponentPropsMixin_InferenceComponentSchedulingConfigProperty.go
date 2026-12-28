package awssagemaker


// The scheduling configuration that determines how inference component copies are placed across available instances.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const inferenceComponentSchedulingConfigProperty: sagemaker.CfnInferenceComponentPropsMixin.InferenceComponentSchedulingConfigProperty = {
//     availabilityZoneBalance: {
//       enforcementMode: 'enforcementMode',
//       maxImbalance: 123,
//     },
//     placementStrategy: 'placementStrategy',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentschedulingconfig.html
//
type CfnInferenceComponentPropsMixin_InferenceComponentSchedulingConfigProperty struct {
	// Configuration for balancing inference component copies across Availability Zones.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentschedulingconfig.html#cfn-sagemaker-inferencecomponent-inferencecomponentschedulingconfig-availabilityzonebalance
	//
	AvailabilityZoneBalance interface{} `field:"optional" json:"availabilityZoneBalance" yaml:"availabilityZoneBalance"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentschedulingconfig.html#cfn-sagemaker-inferencecomponent-inferencecomponentschedulingconfig-placementstrategy
	//
	PlacementStrategy *string `field:"optional" json:"placementStrategy" yaml:"placementStrategy"`
}

