package previewawsdataexchangeevents


// Type definition for SchemaChange.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as dataexchange_events } from '@aws-cdk/mixins-preview/aws-dataexchange';
//   const schemaChange: dataexchange_events.SchemaChangePlannedForDataSet.SchemaChange = {
//     changes: [{
//       description: ['description'],
//       name: ['name'],
//       type: ['type'],
//     }],
//     schemaChangeAt: ['schemaChangeAt'],
//   };
//
// Experimental.
type SchemaChangePlannedForDataSet_SchemaChange struct {
	// Changes property.
	//
	// Specify an array of string values to match this event if the actual value of Changes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Changes *[]*SchemaChangePlannedForDataSet_SchemaChangeItem `field:"optional" json:"changes" yaml:"changes"`
	// SchemaChangeAt property.
	//
	// Specify an array of string values to match this event if the actual value of SchemaChangeAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SchemaChangeAt *[]*string `field:"optional" json:"schemaChangeAt" yaml:"schemaChangeAt"`
}

