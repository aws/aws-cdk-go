package awssagemaker


// Defines how to perform inference generation after a training job is run.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const inferenceSpecificationProperty: sagemaker.CfnModelCardPropsMixin.InferenceSpecificationProperty = {
//     containers: [{
//       image: 'image',
//       modelDataUrl: 'modelDataUrl',
//       nearestModelName: 'nearestModelName',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-inferencespecification.html
//
type CfnModelCardPropsMixin_InferenceSpecificationProperty struct {
	// The Amazon ECR registry path of the Docker image that contains the inference code.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-inferencespecification.html#cfn-sagemaker-modelcard-inferencespecification-containers
	//
	Containers interface{} `field:"optional" json:"containers" yaml:"containers"`
}

