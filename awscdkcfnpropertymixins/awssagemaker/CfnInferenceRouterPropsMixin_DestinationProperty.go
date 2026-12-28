package awssagemaker


// One placement of a routing target's model.
//
// ResourceArn is the destination's identity: changing it is a removal plus an addition.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const destinationProperty: sagemaker.CfnInferenceRouterPropsMixin.DestinationProperty = {
//     resourceArn: 'resourceArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-destination.html
//
type CfnInferenceRouterPropsMixin_DestinationProperty struct {
	// The ARN of a SageMaker endpoint or inference component that serves the routing target.
	//
	// It can be in any Region and account within the Inference Router's partition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-destination.html#cfn-sagemaker-inferencerouter-destination-resourcearn
	//
	ResourceArn *string `field:"optional" json:"resourceArn" yaml:"resourceArn"`
}

