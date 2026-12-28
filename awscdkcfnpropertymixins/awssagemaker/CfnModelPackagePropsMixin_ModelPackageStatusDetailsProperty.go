package awssagemaker


// Specifies the validation and image scan statuses of the model package.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const modelPackageStatusDetailsProperty: sagemaker.CfnModelPackagePropsMixin.ModelPackageStatusDetailsProperty = {
//     validationStatuses: [{
//       failureReason: 'failureReason',
//       name: 'name',
//       status: 'status',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modelpackagestatusdetails.html
//
type CfnModelPackagePropsMixin_ModelPackageStatusDetailsProperty struct {
	// The validation status of the model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modelpackagestatusdetails.html#cfn-sagemaker-modelpackage-modelpackagestatusdetails-validationstatuses
	//
	ValidationStatuses interface{} `field:"optional" json:"validationStatuses" yaml:"validationStatuses"`
}

