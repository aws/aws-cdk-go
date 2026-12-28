package awssagemaker


// Specifies batch transform jobs that SageMaker runs to validate your model package.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const validationSpecificationProperty: sagemaker.CfnModelPackagePropsMixin.ValidationSpecificationProperty = {
//     validationProfiles: [{
//       profileName: 'profileName',
//       transformJobDefinition: {
//         batchStrategy: 'batchStrategy',
//         environment: {
//           environmentKey: 'environment',
//         },
//         maxConcurrentTransforms: 123,
//         maxPayloadInMb: 123,
//         transformInput: {
//           compressionType: 'compressionType',
//           contentType: 'contentType',
//           dataSource: {
//             s3DataSource: {
//               s3DataType: 's3DataType',
//               s3Uri: 's3Uri',
//             },
//           },
//           splitType: 'splitType',
//         },
//         transformOutput: {
//           accept: 'accept',
//           assembleWith: 'assembleWith',
//           kmsKeyId: 'kmsKeyId',
//           s3OutputPath: 's3OutputPath',
//         },
//         transformResources: {
//           instanceCount: 123,
//           instanceType: 'instanceType',
//           volumeKmsKeyId: 'volumeKmsKeyId',
//         },
//       },
//     }],
//     validationRole: 'validationRole',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-validationspecification.html
//
type CfnModelPackagePropsMixin_ValidationSpecificationProperty struct {
	// An array of `ModelPackageValidationProfile` objects, each of which specifies a batch transform job that SageMaker runs to validate your model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-validationspecification.html#cfn-sagemaker-modelpackage-validationspecification-validationprofiles
	//
	ValidationProfiles interface{} `field:"optional" json:"validationProfiles" yaml:"validationProfiles"`
	// The IAM roles to be used for the validation of the model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-validationspecification.html#cfn-sagemaker-modelpackage-validationspecification-validationrole
	//
	ValidationRole *string `field:"optional" json:"validationRole" yaml:"validationRole"`
}

