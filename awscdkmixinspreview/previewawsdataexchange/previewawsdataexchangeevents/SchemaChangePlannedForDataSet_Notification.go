package previewawsdataexchangeevents


// Type definition for Notification.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as dataexchange_events } from '@aws-cdk/mixins-preview/aws-dataexchange';
//   const notification: dataexchange_events.SchemaChangePlannedForDataSet.Notification = {
//     comment: ['comment'],
//     details: {
//       schemaChange: {
//         changes: [{
//           description: ['description'],
//           name: ['name'],
//           type: ['type'],
//         }],
//         schemaChangeAt: ['schemaChangeAt'],
//       },
//     },
//     scope: {
//       lakeFormationTagPolicies: [{
//         database: ['database'],
//         table: ['table'],
//       }],
//       redshiftDataShares: [{
//         arn: ['arn'],
//         database: ['database'],
//         function: ['function'],
//         schema: ['schema'],
//         table: ['table'],
//         view: ['view'],
//       }],
//       s3DataAccesses: [{
//         keyPrefixes: ['keyPrefixes'],
//         keys: ['keys'],
//       }],
//     },
//     type: ['type'],
//   };
//
// Experimental.
type SchemaChangePlannedForDataSet_Notification struct {
	// Comment property.
	//
	// Specify an array of string values to match this event if the actual value of Comment is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Comment *[]*string `field:"optional" json:"comment" yaml:"comment"`
	// Details property.
	//
	// Specify an array of string values to match this event if the actual value of Details is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Details *SchemaChangePlannedForDataSet_Details `field:"optional" json:"details" yaml:"details"`
	// Scope property.
	//
	// Specify an array of string values to match this event if the actual value of Scope is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Scope *SchemaChangePlannedForDataSet_Scope `field:"optional" json:"scope" yaml:"scope"`
	// Type property.
	//
	// Specify an array of string values to match this event if the actual value of Type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
}

