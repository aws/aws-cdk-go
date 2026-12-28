package awssagemaker


// A list of algorithms that were used to create a model package.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const sourceAlgorithmSpecificationProperty: sagemaker.CfnModelPackagePropsMixin.SourceAlgorithmSpecificationProperty = {
//     sourceAlgorithms: [{
//       algorithmName: 'algorithmName',
//       modelDataUrl: 'modelDataUrl',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-sourcealgorithmspecification.html
//
type CfnModelPackagePropsMixin_SourceAlgorithmSpecificationProperty struct {
	// A list of the algorithms that were used to create a model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-sourcealgorithmspecification.html#cfn-sagemaker-modelpackage-sourcealgorithmspecification-sourcealgorithms
	//
	SourceAlgorithms interface{} `field:"optional" json:"sourceAlgorithms" yaml:"sourceAlgorithms"`
}

