package previewawselasticloadbalancingevents


// Type definition for RequestParametersItem_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as elasticloadbalancing_events } from '@aws-cdk/mixins-preview/aws-elasticloadbalancing';
//   const requestParametersItem1: elasticloadbalancing_events.AWSAPICallViaCloudTrail.RequestParametersItem1 = {
//     id: ['id'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParametersItem1 struct {
	// id property.
	//
	// Specify an array of string values to match this event if the actual value of id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Id *[]*string `field:"optional" json:"id" yaml:"id"`
}

