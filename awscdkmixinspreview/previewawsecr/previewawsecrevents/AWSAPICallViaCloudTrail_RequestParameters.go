package previewawsecrevents


// Type definition for RequestParameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecr_events } from '@aws-cdk/mixins-preview/aws-ecr';
//   const requestParameters: ecr_events.AWSAPICallViaCloudTrail.RequestParameters = {
//     acceptedMediaTypes: ['acceptedMediaTypes'],
//     imageIds: [{
//       imageTag: ['imageTag'],
//     }],
//     registryId: ['registryId'],
//     repositoryName: ['repositoryName'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParameters struct {
	// acceptedMediaTypes property.
	//
	// Specify an array of string values to match this event if the actual value of acceptedMediaTypes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AcceptedMediaTypes *[]*string `field:"optional" json:"acceptedMediaTypes" yaml:"acceptedMediaTypes"`
	// imageIds property.
	//
	// Specify an array of string values to match this event if the actual value of imageIds is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImageIds *[]*AWSAPICallViaCloudTrail_RequestParametersItem `field:"optional" json:"imageIds" yaml:"imageIds"`
	// registryId property.
	//
	// Specify an array of string values to match this event if the actual value of registryId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RegistryId *[]*string `field:"optional" json:"registryId" yaml:"registryId"`
	// repositoryName property.
	//
	// Specify an array of string values to match this event if the actual value of repositoryName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Repository reference.
	//
	// Experimental.
	RepositoryName *[]*string `field:"optional" json:"repositoryName" yaml:"repositoryName"`
}

