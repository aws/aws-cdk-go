package previewawsconnectevents


// Type definition for AgentInfo.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as connect_events } from '@aws-cdk/mixins-preview/aws-connect';
//   const agentInfo: connect_events.CodeConnectContact.AgentInfo = {
//     agentArn: ['agentArn'],
//   };
//
// Experimental.
type CodeConnectContact_AgentInfo struct {
	// agentArn property.
	//
	// Specify an array of string values to match this event if the actual value of agentArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AgentArn *[]*string `field:"optional" json:"agentArn" yaml:"agentArn"`
}

