package previewawsecsevents


// Type definition for ResponseElementsItemItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//   const responseElementsItemItem: ecs_events.AWSAPICallViaCloudTrail.ResponseElementsItemItem = {
//     details: [{
//       name: ['name'],
//       value: ['value'],
//     }],
//     id: ['id'],
//     status: ['status'],
//     type: ['type'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_ResponseElementsItemItem struct {
	// details property.
	//
	// Specify an array of string values to match this event if the actual value of details is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Details *[]*AWSAPICallViaCloudTrail_ResponseElementsItemItemItem `field:"optional" json:"details" yaml:"details"`
	// id property.
	//
	// Specify an array of string values to match this event if the actual value of id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Id *[]*string `field:"optional" json:"id" yaml:"id"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
	// type property.
	//
	// Specify an array of string values to match this event if the actual value of type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
}

