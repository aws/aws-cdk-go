package previewawss3events


// Type definition for Object.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as s3_events } from '@aws-cdk/mixins-preview/aws-s3';
//   const objectType: s3_events.ObjectDeleted.ObjectType = {
//     etag: ['etag'],
//     key: ['key'],
//     sequencer: ['sequencer'],
//     versionId: ['versionId'],
//   };
//
// Experimental.
type ObjectDeleted_ObjectType struct {
	// etag property.
	//
	// Specify an array of string values to match this event if the actual value of etag is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Etag *[]*string `field:"optional" json:"etag" yaml:"etag"`
	// key property.
	//
	// Specify an array of string values to match this event if the actual value of key is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Key *[]*string `field:"optional" json:"key" yaml:"key"`
	// sequencer property.
	//
	// Specify an array of string values to match this event if the actual value of sequencer is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Sequencer *[]*string `field:"optional" json:"sequencer" yaml:"sequencer"`
	// version-id property.
	//
	// Specify an array of string values to match this event if the actual value of version-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VersionId *[]*string `field:"optional" json:"versionId" yaml:"versionId"`
}

