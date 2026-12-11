package awssns


// Between condition for a numeric attribute.
//
// Example:
//   import lambda "github.com/aws/aws-cdk-go/awscdk"
//   var fn Function
//
//
//   myTopic := sns.NewTopic(this, jsii.String("MyTopic"))
//
//   // Lambda should receive only message matching the following conditions on attributes:
//   // color: 'red' or 'orange' or begins with 'bl'
//   // size: anything but 'small' or 'medium'
//   // price: between 100 and 200 or greater than 300
//   // store: attribute must be present
//   myTopic.AddSubscription(subscriptions.NewLambdaSubscription(fn, &LambdaSubscriptionProps{
//   	FilterPolicy: map[string]SubscriptionFilter{
//   		"color": sns.SubscriptionFilter_stringFilter(&StringConditions{
//   			Allowlist: &[]*string{
//   				jsii.String("red"),
//   				jsii.String("orange"),
//   			},
//   			MatchPrefixes: &[]*string{
//   				jsii.String("bl"),
//   			},
//   			MatchSuffixes: &[]*string{
//   				jsii.String("ue"),
//   			},
//   		}),
//   		"size": sns.SubscriptionFilter_stringFilter(&StringConditions{
//   			Denylist: &[]*string{
//   				jsii.String("small"),
//   				jsii.String("medium"),
//   			},
//   		}),
//   		"price": sns.SubscriptionFilter_numericFilter(&NumericConditions{
//   			Between: &BetweenCondition{
//   				Start: jsii.Number(100),
//   				Stop: jsii.Number(200),
//   			},
//   			GreaterThan: jsii.Number(300),
//   		}),
//   		"store": sns.SubscriptionFilter_existsFilter(),
//   	},
//   }))
//
type BetweenCondition struct {
	// The start value.
	Start *float64 `field:"required" json:"start" yaml:"start"`
	// The stop value.
	Stop *float64 `field:"required" json:"stop" yaml:"stop"`
}

