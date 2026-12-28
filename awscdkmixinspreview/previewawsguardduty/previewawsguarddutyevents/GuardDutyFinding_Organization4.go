package previewawsguarddutyevents


// Type definition for Organization_4.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const organization4: guardduty_events.GuardDutyFinding.Organization4 = {
//     asn: ['asn'],
//     asnOrg: ['asnOrg'],
//     isp: ['isp'],
//     org: ['org'],
//   };
//
// Experimental.
type GuardDutyFinding_Organization4 struct {
	// asn property.
	//
	// Specify an array of string values to match this event if the actual value of asn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Asn *[]*string `field:"optional" json:"asn" yaml:"asn"`
	// asnOrg property.
	//
	// Specify an array of string values to match this event if the actual value of asnOrg is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AsnOrg *[]*string `field:"optional" json:"asnOrg" yaml:"asnOrg"`
	// isp property.
	//
	// Specify an array of string values to match this event if the actual value of isp is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Isp *[]*string `field:"optional" json:"isp" yaml:"isp"`
	// org property.
	//
	// Specify an array of string values to match this event if the actual value of org is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Org *[]*string `field:"optional" json:"org" yaml:"org"`
}

