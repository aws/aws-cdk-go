package awssagemaker


// Contains data, such as the inputs and targeted instance types that are used in the process of validating the model package.
//
// The data provided in the validation profile is made available to your buyers on AWS Marketplace.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const validationProfileProperty: sagemaker.CfnModelPackagePropsMixin.ValidationProfileProperty = {
//     profileName: 'profileName',
//     transformJobDefinition: {
//       batchStrategy: 'batchStrategy',
//       environment: {
//         environmentKey: 'environment',
//       },
//       maxConcurrentTransforms: 123,
//       maxPayloadInMb: 123,
//       transformInput: {
//         compressionType: 'compressionType',
//         contentType: 'contentType',
//         dataSource: {
//           s3DataSource: {
//             s3DataType: 's3DataType',
//             s3Uri: 's3Uri',
//           },
//         },
//         splitType: 'splitType',
//       },
//       transformOutput: {
//         accept: 'accept',
//         assembleWith: 'assembleWith',
//         kmsKeyId: 'kmsKeyId',
//         s3OutputPath: 's3OutputPath',
//       },
//       transformResources: {
//         instanceCount: 123,
//         instanceType: 'instanceType',
//         volumeKmsKeyId: 'volumeKmsKeyId',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-validationprofile.html
//
type CfnModelPackagePropsMixin_ValidationProfileProperty struct {
	// The name of the profile for the model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-validationprofile.html#cfn-sagemaker-modelpackage-validationprofile-profilename
	//
	ProfileName *string `field:"optional" json:"profileName" yaml:"profileName"`
	// The `TransformJobDefinition` object that describes the transform job used for the validation of the model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-validationprofile.html#cfn-sagemaker-modelpackage-validationprofile-transformjobdefinition
	//
	TransformJobDefinition interface{} `field:"optional" json:"transformJobDefinition" yaml:"transformJobDefinition"`
}

