package previewawsglueevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.glue@GlueDataCatalogTableStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as glue_events } from '@aws-cdk/mixins-preview/aws-glue';
//   const glueDataCatalogTableStateChangeProps: glue_events.GlueDataCatalogTableStateChange.GlueDataCatalogTableStateChangeProps = {
//     changedPartitions: ['changedPartitions'],
//     databaseName: ['databaseName'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     tableName: ['tableName'],
//     typeOfChange: ['typeOfChange'],
//   };
//
// Experimental.
type GlueDataCatalogTableStateChange_GlueDataCatalogTableStateChangeProps struct {
	// changedPartitions property.
	//
	// Specify an array of string values to match this event if the actual value of changedPartitions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ChangedPartitions *[]*string `field:"optional" json:"changedPartitions" yaml:"changedPartitions"`
	// databaseName property.
	//
	// Specify an array of string values to match this event if the actual value of databaseName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Database reference.
	//
	// Experimental.
	DatabaseName *[]*string `field:"optional" json:"databaseName" yaml:"databaseName"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// tableName property.
	//
	// Specify an array of string values to match this event if the actual value of tableName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TableName *[]*string `field:"optional" json:"tableName" yaml:"tableName"`
	// typeOfChange property.
	//
	// Specify an array of string values to match this event if the actual value of typeOfChange is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TypeOfChange *[]*string `field:"optional" json:"typeOfChange" yaml:"typeOfChange"`
}

