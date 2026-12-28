package previewawsdataexchangeevents


// Type definition for Scope.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as dataexchange_events } from '@aws-cdk/mixins-preview/aws-dataexchange';
//   const scope_: dataexchange_events.DataUpdatedInDataSet.Scope = {
//     lakeFormationTagPolicies: [{
//       database: ['database'],
//       table: ['table'],
//     }],
//     redshiftDataShares: [{
//       arn: ['arn'],
//       database: ['database'],
//       function: ['function'],
//       schema: ['schema'],
//       view: ['view'],
//     }],
//     s3DataAccesses: [{
//       keyPrefixes: ['keyPrefixes'],
//       keys: ['keys'],
//     }],
//   };
//
// Experimental.
type DataUpdatedInDataSet_Scope struct {
	// LakeFormationTagPolicies property.
	//
	// Specify an array of string values to match this event if the actual value of LakeFormationTagPolicies is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LakeFormationTagPolicies *[]*DataUpdatedInDataSet_LakeFormationTagPolicyDetails `field:"optional" json:"lakeFormationTagPolicies" yaml:"lakeFormationTagPolicies"`
	// RedshiftDataShares property.
	//
	// Specify an array of string values to match this event if the actual value of RedshiftDataShares is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RedshiftDataShares *[]*DataUpdatedInDataSet_RedshiftDataShareDetails `field:"optional" json:"redshiftDataShares" yaml:"redshiftDataShares"`
	// S3DataAccesses property.
	//
	// Specify an array of string values to match this event if the actual value of S3DataAccesses is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3DataAccesses *[]*DataUpdatedInDataSet_S3DataAccessDetails `field:"optional" json:"s3DataAccesses" yaml:"s3DataAccesses"`
}

