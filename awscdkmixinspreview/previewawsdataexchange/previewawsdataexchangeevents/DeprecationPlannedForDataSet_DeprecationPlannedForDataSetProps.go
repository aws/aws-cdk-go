package previewawsdataexchangeevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.dataexchange@DeprecationPlannedForDataSet event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as dataexchange_events } from '@aws-cdk/mixins-preview/aws-dataexchange';
//   const deprecationPlannedForDataSetProps: dataexchange_events.DeprecationPlannedForDataSet.DeprecationPlannedForDataSetProps = {
//     dataSet: {
//       assetType: ['assetType'],
//       id: ['id'],
//       name: ['name'],
//     },
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     notification: {
//       comment: ['comment'],
//       details: {
//         deprecation: {
//           deprecationAt: ['deprecationAt'],
//         },
//       },
//       scope: {
//         lakeFormationTagPolicies: [{
//           database: ['database'],
//           table: ['table'],
//         }],
//         redshiftDataShares: [{
//           arn: ['arn'],
//           database: ['database'],
//           function: ['function'],
//           schema: ['schema'],
//           table: ['table'],
//           view: ['view'],
//         }],
//         s3DataAccesses: [{
//           keyPrefixes: ['keyPrefixes'],
//           keys: ['keys'],
//         }],
//       },
//       type: ['type'],
//     },
//     product: {
//       id: ['id'],
//       name: ['name'],
//       providerContact: ['providerContact'],
//     },
//   };
//
// Experimental.
type DeprecationPlannedForDataSet_DeprecationPlannedForDataSetProps struct {
	// DataSet property.
	//
	// Specify an array of string values to match this event if the actual value of DataSet is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DataSet *DeprecationPlannedForDataSet_DataSet `field:"optional" json:"dataSet" yaml:"dataSet"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// Notification property.
	//
	// Specify an array of string values to match this event if the actual value of Notification is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Notification *DeprecationPlannedForDataSet_Notification `field:"optional" json:"notification" yaml:"notification"`
	// Product property.
	//
	// Specify an array of string values to match this event if the actual value of Product is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Product *DeprecationPlannedForDataSet_Product `field:"optional" json:"product" yaml:"product"`
}

