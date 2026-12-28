package awssagemaker


// Identifies the resources to deploy for a monitoring job.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const monitoringResourcesProperty: sagemaker.CfnModelQualityJobDefinitionPropsMixin.MonitoringResourcesProperty = {
//     clusterConfig: {
//       instanceCount: 123,
//       instanceType: 'instanceType',
//       volumeKmsKeyId: 'volumeKmsKeyId',
//       volumeSizeInGb: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelqualityjobdefinition-monitoringresources.html
//
type CfnModelQualityJobDefinitionPropsMixin_MonitoringResourcesProperty struct {
	// The configuration for the cluster resources used to run the processing job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelqualityjobdefinition-monitoringresources.html#cfn-sagemaker-modelqualityjobdefinition-monitoringresources-clusterconfig
	//
	ClusterConfig interface{} `field:"optional" json:"clusterConfig" yaml:"clusterConfig"`
}

