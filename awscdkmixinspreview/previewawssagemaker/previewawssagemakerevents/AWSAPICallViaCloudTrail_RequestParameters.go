package previewawssagemakerevents


// Type definition for RequestParameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//
//   declare const tags: any;
//   const requestParameters: sagemaker_events.AWSAPICallViaCloudTrail.RequestParameters = {
//     algorithmSpecification: {
//       trainingImage: ['trainingImage'],
//       trainingInputMode: ['trainingInputMode'],
//     },
//     enableInterContainerTrafficEncryption: ['enableInterContainerTrafficEncryption'],
//     enableManagedSpotTraining: ['enableManagedSpotTraining'],
//     enableNetworkIsolation: ['enableNetworkIsolation'],
//     endpointConfigName: ['endpointConfigName'],
//     endpointName: ['endpointName'],
//     executionRoleArn: ['executionRoleArn'],
//     hyperParameters: {
//       evalMetric: ['evalMetric'],
//       numRound: ['numRound'],
//       objective: ['objective'],
//     },
//     inputDataConfig: [{
//       channelName: ['channelName'],
//       contentType: ['contentType'],
//       dataSource: {
//         s3DataSource: {
//           s3DataDistributionType: ['s3DataDistributionType'],
//           s3DataType: ['s3DataType'],
//           s3Uri: ['s3Uri'],
//         },
//       },
//     }],
//     modelName: ['modelName'],
//     outputDataConfig: {
//       removeJobNameFromS3OutputPath: ['removeJobNameFromS3OutputPath'],
//       s3OutputPath: ['s3OutputPath'],
//     },
//     primaryContainer: {
//       containerHostname: ['containerHostname'],
//       image: ['image'],
//       modelDataUrl: ['modelDataUrl'],
//     },
//     productionVariants: [{
//       initialInstanceCount: ['initialInstanceCount'],
//       initialVariantWeight: ['initialVariantWeight'],
//       instanceType: ['instanceType'],
//       modelName: ['modelName'],
//       variantName: ['variantName'],
//     }],
//     resourceConfig: {
//       instanceCount: ['instanceCount'],
//       instanceType: ['instanceType'],
//       volumeSizeInGb: ['volumeSizeInGb'],
//     },
//     roleArn: ['roleArn'],
//     stoppingCondition: {
//       maxRuntimeInSeconds: ['maxRuntimeInSeconds'],
//     },
//     tags: [tags],
//     trainingJobName: ['trainingJobName'],
//     transformInput: {
//       compressionType: ['compressionType'],
//       contentType: ['contentType'],
//       dataSource: {
//         s3DataSource: {
//           s3DataType: ['s3DataType'],
//           s3Uri: ['s3Uri'],
//         },
//       },
//     },
//     transformJobName: ['transformJobName'],
//     transformOutput: {
//       s3OutputPath: ['s3OutputPath'],
//     },
//     transformResources: {
//       instanceCount: ['instanceCount'],
//       instanceType: ['instanceType'],
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParameters struct {
	// algorithmSpecification property.
	//
	// Specify an array of string values to match this event if the actual value of algorithmSpecification is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AlgorithmSpecification *AWSAPICallViaCloudTrail_AlgorithmSpecification `field:"optional" json:"algorithmSpecification" yaml:"algorithmSpecification"`
	// enableInterContainerTrafficEncryption property.
	//
	// Specify an array of string values to match this event if the actual value of enableInterContainerTrafficEncryption is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EnableInterContainerTrafficEncryption *[]*string `field:"optional" json:"enableInterContainerTrafficEncryption" yaml:"enableInterContainerTrafficEncryption"`
	// enableManagedSpotTraining property.
	//
	// Specify an array of string values to match this event if the actual value of enableManagedSpotTraining is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EnableManagedSpotTraining *[]*string `field:"optional" json:"enableManagedSpotTraining" yaml:"enableManagedSpotTraining"`
	// enableNetworkIsolation property.
	//
	// Specify an array of string values to match this event if the actual value of enableNetworkIsolation is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EnableNetworkIsolation *[]*string `field:"optional" json:"enableNetworkIsolation" yaml:"enableNetworkIsolation"`
	// endpointConfigName property.
	//
	// Specify an array of string values to match this event if the actual value of endpointConfigName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EndpointConfigName *[]*string `field:"optional" json:"endpointConfigName" yaml:"endpointConfigName"`
	// endpointName property.
	//
	// Specify an array of string values to match this event if the actual value of endpointName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EndpointName *[]*string `field:"optional" json:"endpointName" yaml:"endpointName"`
	// executionRoleArn property.
	//
	// Specify an array of string values to match this event if the actual value of executionRoleArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExecutionRoleArn *[]*string `field:"optional" json:"executionRoleArn" yaml:"executionRoleArn"`
	// hyperParameters property.
	//
	// Specify an array of string values to match this event if the actual value of hyperParameters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HyperParameters *AWSAPICallViaCloudTrail_HyperParameters `field:"optional" json:"hyperParameters" yaml:"hyperParameters"`
	// inputDataConfig property.
	//
	// Specify an array of string values to match this event if the actual value of inputDataConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InputDataConfig *[]*AWSAPICallViaCloudTrail_RequestParametersItem2 `field:"optional" json:"inputDataConfig" yaml:"inputDataConfig"`
	// modelName property.
	//
	// Specify an array of string values to match this event if the actual value of modelName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ModelName *[]*string `field:"optional" json:"modelName" yaml:"modelName"`
	// outputDataConfig property.
	//
	// Specify an array of string values to match this event if the actual value of outputDataConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OutputDataConfig *AWSAPICallViaCloudTrail_OutputDataConfig `field:"optional" json:"outputDataConfig" yaml:"outputDataConfig"`
	// primaryContainer property.
	//
	// Specify an array of string values to match this event if the actual value of primaryContainer is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PrimaryContainer *AWSAPICallViaCloudTrail_PrimaryContainer `field:"optional" json:"primaryContainer" yaml:"primaryContainer"`
	// productionVariants property.
	//
	// Specify an array of string values to match this event if the actual value of productionVariants is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ProductionVariants *[]*AWSAPICallViaCloudTrail_RequestParametersItem `field:"optional" json:"productionVariants" yaml:"productionVariants"`
	// resourceConfig property.
	//
	// Specify an array of string values to match this event if the actual value of resourceConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResourceConfig *AWSAPICallViaCloudTrail_ResourceConfig `field:"optional" json:"resourceConfig" yaml:"resourceConfig"`
	// roleArn property.
	//
	// Specify an array of string values to match this event if the actual value of roleArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RoleArn *[]*string `field:"optional" json:"roleArn" yaml:"roleArn"`
	// stoppingCondition property.
	//
	// Specify an array of string values to match this event if the actual value of stoppingCondition is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StoppingCondition *AWSAPICallViaCloudTrail_StoppingCondition `field:"optional" json:"stoppingCondition" yaml:"stoppingCondition"`
	// tags property.
	//
	// Specify an array of string values to match this event if the actual value of tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]interface{} `field:"optional" json:"tags" yaml:"tags"`
	// trainingJobName property.
	//
	// Specify an array of string values to match this event if the actual value of trainingJobName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TrainingJobName *[]*string `field:"optional" json:"trainingJobName" yaml:"trainingJobName"`
	// transformInput property.
	//
	// Specify an array of string values to match this event if the actual value of transformInput is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformInput *AWSAPICallViaCloudTrail_TransformInput `field:"optional" json:"transformInput" yaml:"transformInput"`
	// transformJobName property.
	//
	// Specify an array of string values to match this event if the actual value of transformJobName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformJobName *[]*string `field:"optional" json:"transformJobName" yaml:"transformJobName"`
	// transformOutput property.
	//
	// Specify an array of string values to match this event if the actual value of transformOutput is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformOutput *AWSAPICallViaCloudTrail_TransformOutput `field:"optional" json:"transformOutput" yaml:"transformOutput"`
	// transformResources property.
	//
	// Specify an array of string values to match this event if the actual value of transformResources is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformResources *AWSAPICallViaCloudTrail_TransformResources `field:"optional" json:"transformResources" yaml:"transformResources"`
}

