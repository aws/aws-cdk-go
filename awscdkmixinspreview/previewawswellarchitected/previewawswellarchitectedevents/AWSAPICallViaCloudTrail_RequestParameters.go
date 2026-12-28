package previewawswellarchitectedevents


// Type definition for RequestParameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as wellarchitected_events } from '@aws-cdk/mixins-preview/aws-wellarchitected';
//   const requestParameters: wellarchitected_events.AWSAPICallViaCloudTrail.RequestParameters = {
//     clientRequestToken: ['clientRequestToken'],
//     isMajorVersion: ['isMajorVersion'],
//     lensAlias: ['lensAlias'],
//     lensVersion: ['lensVersion'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParameters struct {
	// ClientRequestToken property.
	//
	// Specify an array of string values to match this event if the actual value of ClientRequestToken is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ClientRequestToken *[]*string `field:"optional" json:"clientRequestToken" yaml:"clientRequestToken"`
	// IsMajorVersion property.
	//
	// Specify an array of string values to match this event if the actual value of IsMajorVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	IsMajorVersion *[]*string `field:"optional" json:"isMajorVersion" yaml:"isMajorVersion"`
	// LensAlias property.
	//
	// Specify an array of string values to match this event if the actual value of LensAlias is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LensAlias *[]*string `field:"optional" json:"lensAlias" yaml:"lensAlias"`
	// LensVersion property.
	//
	// Specify an array of string values to match this event if the actual value of LensVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LensVersion *[]*string `field:"optional" json:"lensVersion" yaml:"lensVersion"`
}

