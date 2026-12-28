package previewawssagemakerevents


// Type definition for ResourceConfig.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const resourceConfig: sagemaker_events.SageMakerHyperParameterTuningJobStateChange.ResourceConfig = {
//     instanceCount: ['instanceCount'],
//     instanceType: ['instanceType'],
//     volumeKmsKeyId: ['volumeKmsKeyId'],
//     volumeSizeInGb: ['volumeSizeInGb'],
//   };
//
// Experimental.
type SageMakerHyperParameterTuningJobStateChange_ResourceConfig struct {
	// InstanceCount property.
	//
	// Specify an array of string values to match this event if the actual value of InstanceCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceCount *[]*string `field:"optional" json:"instanceCount" yaml:"instanceCount"`
	// InstanceType property.
	//
	// Specify an array of string values to match this event if the actual value of InstanceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceType *[]*string `field:"optional" json:"instanceType" yaml:"instanceType"`
	// VolumeKmsKeyId property.
	//
	// Specify an array of string values to match this event if the actual value of VolumeKmsKeyId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VolumeKmsKeyId *[]*string `field:"optional" json:"volumeKmsKeyId" yaml:"volumeKmsKeyId"`
	// VolumeSizeInGB property.
	//
	// Specify an array of string values to match this event if the actual value of VolumeSizeInGB is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VolumeSizeInGb *[]*string `field:"optional" json:"volumeSizeInGb" yaml:"volumeSizeInGb"`
}

