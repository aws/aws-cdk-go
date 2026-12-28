package awssagemaker


// A specification for one instance type, for use in Specifications.
//
// InstanceType is required here, and is not accepted on the singular Specification. BaseInferenceComponentName is not accepted here either: adapter inference components are supported only on the singular Specification.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const inferenceComponentSpecificationForInstanceTypeProperty: sagemaker.CfnInferenceComponentPropsMixin.InferenceComponentSpecificationForInstanceTypeProperty = {
//     computeResourceRequirements: {
//       maxMemoryRequiredInMb: 123,
//       minMemoryRequiredInMb: 123,
//       numberOfAcceleratorDevicesRequired: 123,
//       numberOfCpuCoresRequired: 123,
//     },
//     container: {
//       artifactUrl: 'artifactUrl',
//       containerMetricsConfig: {
//         metricsEndpoints: [{
//           metricPublishFrequencyInSeconds: 123,
//           metricsEndpointPath: 'metricsEndpointPath',
//         }],
//       },
//       environment: {
//         environmentKey: 'environment',
//       },
//       image: 'image',
//     },
//     currentDataCacheConfig: {
//       enableCaching: false,
//     },
//     dataCacheConfig: {
//       enableCaching: false,
//     },
//     instanceType: 'instanceType',
//     modelName: 'modelName',
//     schedulingConfig: {
//       availabilityZoneBalance: {
//         enforcementMode: 'enforcementMode',
//         maxImbalance: 123,
//       },
//       placementStrategy: 'placementStrategy',
//     },
//     startupParameters: {
//       containerStartupHealthCheckTimeoutInSeconds: 123,
//       modelDataDownloadTimeoutInSeconds: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype.html
//
type CfnInferenceComponentPropsMixin_InferenceComponentSpecificationForInstanceTypeProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype.html#cfn-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype-computeresourcerequirements
	//
	ComputeResourceRequirements interface{} `field:"optional" json:"computeResourceRequirements" yaml:"computeResourceRequirements"`
	// Container specification for one Specifications entry.
	//
	// Distinct from InferenceComponentContainerSpecification: DescribeInferenceComponent returns no per-entry DeployedImage (VERIFIED in us-west-2), so DeployedImage is intentionally omitted here and this definition can never be aggregated into a plural READ response. The singular InferenceComponentContainerSpecification keeps DeployedImage - the service DOES return it there.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype.html#cfn-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype-container
	//
	Container interface{} `field:"optional" json:"container" yaml:"container"`
	// Settings that affect how the inference component caches data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype.html#cfn-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype-currentdatacacheconfig
	//
	CurrentDataCacheConfig interface{} `field:"optional" json:"currentDataCacheConfig" yaml:"currentDataCacheConfig"`
	// Settings that affect how the inference component caches data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype.html#cfn-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype-datacacheconfig
	//
	DataCacheConfig interface{} `field:"optional" json:"dataCacheConfig" yaml:"dataCacheConfig"`
	// An ML compute instance type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype.html#cfn-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype-instancetype
	//
	InstanceType *string `field:"optional" json:"instanceType" yaml:"instanceType"`
	// The name of the model to use with the inference component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype.html#cfn-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype-modelname
	//
	ModelName *string `field:"optional" json:"modelName" yaml:"modelName"`
	// The scheduling configuration that determines how inference component copies are placed across available instances.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype.html#cfn-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype-schedulingconfig
	//
	SchedulingConfig interface{} `field:"optional" json:"schedulingConfig" yaml:"schedulingConfig"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype.html#cfn-sagemaker-inferencecomponent-inferencecomponentspecificationforinstancetype-startupparameters
	//
	StartupParameters interface{} `field:"optional" json:"startupParameters" yaml:"startupParameters"`
}

