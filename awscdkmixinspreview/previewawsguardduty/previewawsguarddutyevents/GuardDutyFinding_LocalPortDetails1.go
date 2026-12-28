package previewawsguarddutyevents


// Type definition for LocalPortDetails_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const localPortDetails1: guardduty_events.GuardDutyFinding.LocalPortDetails1 = {
//     port: ['port'],
//     portName: ['portName'],
//   };
//
// Experimental.
type GuardDutyFinding_LocalPortDetails1 struct {
	// port property.
	//
	// Specify an array of string values to match this event if the actual value of port is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Port *[]*string `field:"optional" json:"port" yaml:"port"`
	// portName property.
	//
	// Specify an array of string values to match this event if the actual value of portName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PortName *[]*string `field:"optional" json:"portName" yaml:"portName"`
}

