package awssagemaker


// The inputs for a processing job.
//
// The processing input must specify exactly one of either `S3Input` or `DatasetDefinition` types.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const processingInputsObjectProperty: sagemaker.CfnProcessingJobPropsMixin.ProcessingInputsObjectProperty = {
//     appManaged: false,
//     datasetDefinition: {
//       athenaDatasetDefinition: {
//         catalog: 'catalog',
//         database: 'database',
//         kmsKeyId: 'kmsKeyId',
//         outputCompression: 'outputCompression',
//         outputFormat: 'outputFormat',
//         outputS3Uri: 'outputS3Uri',
//         queryString: 'queryString',
//         workGroup: 'workGroup',
//       },
//       dataDistributionType: 'dataDistributionType',
//       inputMode: 'inputMode',
//       localPath: 'localPath',
//       redshiftDatasetDefinition: {
//         clusterId: 'clusterId',
//         clusterRoleArn: 'clusterRoleArn',
//         database: 'database',
//         dbUser: 'dbUser',
//         kmsKeyId: 'kmsKeyId',
//         outputCompression: 'outputCompression',
//         outputFormat: 'outputFormat',
//         outputS3Uri: 'outputS3Uri',
//         queryString: 'queryString',
//       },
//     },
//     inputName: 'inputName',
//     s3Input: {
//       localPath: 'localPath',
//       s3CompressionType: 's3CompressionType',
//       s3DataDistributionType: 's3DataDistributionType',
//       s3DataType: 's3DataType',
//       s3InputMode: 's3InputMode',
//       s3Uri: 's3Uri',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-processingjob-processinginputsobject.html
//
type CfnProcessingJobPropsMixin_ProcessingInputsObjectProperty struct {
	// When `True` , input operations such as data download are managed natively by the processing job application.
	//
	// When `False` (default), input operations are managed by Amazon SageMaker.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-processingjob-processinginputsobject.html#cfn-sagemaker-processingjob-processinginputsobject-appmanaged
	//
	AppManaged interface{} `field:"optional" json:"appManaged" yaml:"appManaged"`
	// Configuration for Dataset Definition inputs.
	//
	// The Dataset Definition input must specify exactly one of either `AthenaDatasetDefinition` or `RedshiftDatasetDefinition` types.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-processingjob-processinginputsobject.html#cfn-sagemaker-processingjob-processinginputsobject-datasetdefinition
	//
	DatasetDefinition interface{} `field:"optional" json:"datasetDefinition" yaml:"datasetDefinition"`
	// The name for the processing job input.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-processingjob-processinginputsobject.html#cfn-sagemaker-processingjob-processinginputsobject-inputname
	//
	InputName *string `field:"optional" json:"inputName" yaml:"inputName"`
	// Configuration for downloading input data from Amazon S3 into the processing container.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-processingjob-processinginputsobject.html#cfn-sagemaker-processingjob-processinginputsobject-s3input
	//
	S3Input interface{} `field:"optional" json:"s3Input" yaml:"s3Input"`
}

